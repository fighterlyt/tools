package redis

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/pkg/errors"

	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

var (
	// ErrEmptyLockKey  锁key为空
	ErrEmptyLockKey = errors.New("key不能为空")
	now             = func() string {
		return time.Now().Format(`2006-01-02 15:04:05.000`)
	}
)

// locker 基于redsync的redis分布式锁
type locker struct {
	redSync *redsync.Redsync
	logger  Logger
}

/*
NewLocker 构建一个分布式锁管理器
参数:
*	redisClient	*redis.Client	redis客户端
*	logger     	Logger       	日志器，可以为空
返回值:
*	Locker     	Locker       	日志器
*/
func NewLocker(redisClient *redis.Client, logger Logger) Locker {
	if logger == nil {
		logger = noopLogger{}
	}

	return &locker{
		redSync: redsync.New(goredis.NewPool(redisClient)),
		logger:  logger,
	}
}

/*
GetMutex 获取分布式锁
参数:
*	key           	string           	分布式锁key，不能为空
*	expire        	time.Duration    	锁的有效期
*	options       	[]Option         	参数
*	redsyncOptions	...redsync.Option	底层redsync的配置
返回值:
*	mutex         	Mutex            	分布式锁
*	err           	error            	错误
*/
func (l locker) GetMutex(key string, expire time.Duration, options []Option, redsyncOptions ...redsync.Option) (mutex Mutex, err error) {
	if strings.TrimSpace(key) == `` {
		return nil, ErrEmptyLockKey
	}

	redsyncOptions = append(redsyncOptions, redsync.WithExpiry(expire))

	underMutex := l.redSync.NewMutex(key, redsyncOptions...)

	targetMutex := newMutex(underMutex, expire, l.logger, key)

	for _, option := range options {
		if option != nil {
			option(targetMutex)
		}
	}

	return targetMutex, nil
}

func (l locker) GetMutexAndLock(ctx context.Context, key string, expire time.Duration, options []Option, redsyncOptions ...redsync.Option) (mutex Mutex, err error) {
	if mutex, err = l.GetMutex(key, expire, options, redsyncOptions...); err != nil {
		return nil, errors.Wrap(err, `获取锁`)
	}

	if err = mutex.Lock(ctx); err != nil {
		return nil, errors.Wrap(err, `加锁`)
	}

	return mutex, nil
}

func (l locker) TryLock(ctx context.Context, key string, expire time.Duration, options []Option, redsyncOptions ...redsync.Option) (mutex Mutex, err error) {
	if mutex, err = l.GetMutex(key, expire, options, redsyncOptions...); err != nil {
		return nil, errors.Wrap(err, `获取锁`)
	}

	var (
		locked bool
	)

	if locked, err = mutex.TryLock(ctx); err != nil {
		return nil, errors.Wrap(err, `加锁`)
	}

	if locked {
		return mutex, nil
	}

	return nil, nil
}

// mutex 真实的mutex,实现了Mutex接口
type mutex struct {
	lockTime     time.Time
	logger       Logger
	mutex        *redsync.Mutex
	exit         chan struct{}
	lock         *sync.Mutex
	extend       *AutoExtendStrategy
	extendTicker *time.Ticker
	expiredTimer *time.Timer
	key          string
	expire       time.Duration
}

/*
newMutex 构建一个mutex
参数:
*	innerMutex	*redsync.Mutex	底层的redsync.Mutex
*	expire    	time.Duration	过期时间
*	logger		Logger			日志器
*	key			string			锁的key
返回值:
*	*mutex		*mutex
*/
func newMutex(innerMutex *redsync.Mutex, expire time.Duration, logger Logger, key string) *mutex {
	return &mutex{
		mutex:  innerMutex,
		expire: expire,
		exit:   make(chan struct{}),
		lock:   &sync.Mutex{},
		extend: defaultStrategy,
		logger: logger,
		key:    key,
	}
}
func (m *mutex) TryLock(ctx context.Context) (locked bool, err error) {
	if err = m.mutex.TryLockContext(ctx); err == nil {
		if m.extend.ForbidExtend() { // 是否禁止自动续期功能
			return true, nil
		}

		_ = m.autoExtend(ctx)

		return true, nil
	}

	if !errors.Is(err, redsync.RedisError{}) {
		return false, nil
	}

	return false, err
}

/*
Lock 加锁
参数:
返回值:
*	error	error
说明:

	并发的go routine 启动之后，只会从某一个case 中return
	*   <-ticker.C 此时，会对锁进行延期，如果延期失败，会清理掉ticker,同时清理m.exit
	*   <-m.exit 此时，会清理ticker ,必然由m.UnLock 触发
		*   m.UnLock 会关闭m.exit
*/

/*
Lock 加锁
参数:
*	ctx  	context.Context	上下文
返回值:
*	error	error          	错误
说明:

	根据自动续期策略并发一个go routine 进行处理
*/
func (m *mutex) Lock(ctx context.Context) error {
	m.logger.Infof(ctx, `[%s][%p]:lock[%s]`, now(), m, m.key)

	// 锁
	if err := m.mutex.LockContext(ctx); err != nil {
		m.logger.Errorf(ctx, `[%s][%p]:lock[%s] err:%s`, now(), m, m.key, err.Error())

		return err
	}

	m.logger.Infof(ctx, `[%s][%p]:lock[%s] is acquired until %s`, now(), m, m.key, m.mutex.Until().String())

	m.lockTime = time.Now()

	if m.extend.ForbidExtend() { // 是否禁止自动续期功能
		return nil
	}

	return m.autoExtend(ctx)
}

func (m *mutex) LockUntilSuccess(ctx context.Context) error {
	m.logger.Infof(ctx, `[%s][%p]:lock[%s]`, now(), m, m.key)

	for {
		// 锁
		if err := m.mutex.LockContext(ctx); err != nil {
			if errors.Is(err, redsync.ErrFailed) {
				continue
			}

			m.logger.Errorf(ctx, `[%s][%p]:lock[%s] err:%s`, now(), m, m.key, err.Error())

			return err
		}

		break
	}

	m.logger.Infof(ctx, `[%s][%p]:lock[%s] is acquired until %s`, now(), m, m.key, m.mutex.Until().String())

	m.lockTime = time.Now()

	if m.extend.ForbidExtend() { // 是否禁止自动续期功能
		return nil
	}

	return m.autoExtend(ctx)
}

func (m mutex) getExpiredTimer() <-chan time.Time {
	if m.expiredTimer != nil {
		return m.expiredTimer.C
	}

	return nil
}

/*
autoExtend 自动续期
参数:
*	ctx  	context.Context	上下文
返回值:
*	error	error			返回值1
*/
func (m *mutex) autoExtend(ctx context.Context) error {
	m.logger.Infof(ctx, `[%s][%p] auto extend goroutine started`, now(), m)

	// 自动续期
	go func() {
		defer func() {
			if x := recover(); x != nil {
				m.logger.Errorf(ctx, `[%s][%p] autoExtend panic:%v`, now, m, x)
			}
		}()

		m.extendFunc(ctx)
	}()

	return nil
}

func (m *mutex) extendFunc(ctx context.Context) {
	m.expiredTimer = m.extend.finish(m.lockTime)

	expired := m.getExpiredTimer() // 续期过期时间

	// 计算续期时间点
	interval := time.Duration(int64(m.expire) * m.extend.rate / 100)

	m.extendTicker = time.NewTicker(interval)

	extendTicker := m.extendTicker.C

	m.logger.Infof(ctx, `[%s][%p]:auto extend select,interval[%s], extendTicker!=nil [%v]`, now(), m, interval.String(), m.extendTicker != nil)

	for { // 注意： 这里将case 的每个分支的变量提前求值,避免了后续清理时,设置为nil导致的panic
		select {
		case <-m.exit: // 收到退出信号，关闭定时器
			m.logger.Infof(ctx, `[%s][%p]:auto extend exit by close`, now(), m)

			m.clean(ctx, false, true) // 已关闭才会收到，所以不需要关闭

			return
		case <-extendTicker: // 到期,自动续期
			m.logger.Infof(ctx, `[%s][%p]:auto extend try extend`, now(), m)

			ok, err := m.mutex.ExtendContext(ctx)
			if err != nil || !ok { // 如果加锁失败，或者已经逾期，清理内部数据
				m.clean(ctx, true, true)

				return
			}
		case <-expired: // 续期结果，需要退出
			m.logger.Infof(ctx, `[%s][%p]:auto extend exit by expire`, now(), m)

			m.clean(ctx, true, true)

			return
		}
	}
}

/*
clean 清理
参数:
*	ctx      	context.Context	上下文
*	needClose	bool           	是否需要关闭退出channel
*	needLock 	bool           	是否需要加锁
返回值:
*/
func (m *mutex) clean(ctx context.Context, needClose, needLock bool) {
	m.logger.Infof(ctx, `[%s][%p]:clean needClose[%v] needLock[%v]`, now(), m, needClose, needLock)

	if needLock {
		m.lock.Lock()
		defer m.lock.Unlock()
	}

	if m.extendTicker != nil { // 定时续期
		m.extendTicker.Stop()
		m.extendTicker = nil
	}

	if m.expiredTimer != nil { // 过期通知
		m.expiredTimer.Stop()
		m.expiredTimer = nil
	}

	if needClose && m.exit != nil {
		close(m.exit)
		m.exit = nil
	}
}

/*
UnLock 解锁
参数:
*	ctx 	context.Context 上下文呢
返回值:
*	error	error
*/
func (m *mutex) UnLock(ctx context.Context) error {
	m.logger.Infof(ctx, `[%s][%p]:UnLock`, now(), m)

	m.lock.Lock()
	defer m.lock.Unlock()

	m.clean(ctx, true, false)
	_, err := m.mutex.UnlockContext(ctx)

	return err
}

func (m *mutex) UnLockWithoutError(ctx context.Context, logger *zap.Logger, msg string) {
	err := m.UnLock(ctx)

	if err != nil && logger != nil {
		logger.Error(msg, zap.Error(err))

		return
	}
}

/*
Valid 判断锁是否有效
参数:
返回值:
*	bool 	bool
*/
func (m *mutex) Valid() (bool, error) {
	return time.Now().Before(m.mutex.Until()), nil
}
