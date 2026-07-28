package helpers

import (
	"context"
	"sync"

	"github.com/fighterlyt/log"
	"go.uber.org/atomic"
	"go.uber.org/zap"
)

func Go(logger log.Logger, desc string, job func()) {
	if job == nil {
		return
	}

	go func() {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))
			}
		}()

		job()
	}()
}

/*
Go1 方法说明
参数:
*	logger	log.Logger	参数1
*	desc  	string    	参数2
*	t     	T         	参数3
*	job   	func(T)   	参数4
返回值:
*/
func Go1[T any](logger log.Logger, desc string, t T, job func(T)) {
	if job == nil {
		return
	}

	go func() {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))
			}
		}()

		job(t)
	}()
}

func Go2[T1, T2 any](logger log.Logger, desc string, t1 T1, t2 T2, job func(T1, T2)) {
	if job == nil {
		return
	}

	defer func() {
		if x := recover(); x != nil {
			logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))
		}
	}()

	go job(t1, t2)
}

func Go3[T1, T2, T3 any](logger log.Logger, desc string, t1 T1, t2 T2, t3 T3, job func(T1, T2, T3)) {
	if job == nil {
		return
	}

	go func() {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))
			}
		}()

		job(t1, t2, t3)
	}()
}

func Go4[T1, T2, T3, T4 any](logger log.Logger, desc string, t1 T1, t2 T2, t3 T3, t4 T4, job func(T1, T2, T3, T4)) {
	if job == nil {
		return
	}

	go func() {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))
			}
		}()

		job(t1, t2, t3, t4)
	}()
}

func Go5[T1, T2, T3, T4, T5 any](logger log.Logger, desc string, t1 T1, t2 T2, t3 T3, t4 T4, t5 T5, job func(T1, T2, T3, T4, T5)) { //nolint:lll
	if job == nil {
		return
	}

	go func() {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))
			}
		}()

		job(t1, t2, t3, t4, t5)
	}()
}

func Go6[T1, T2, T3, T4, T5, T6 any](logger log.Logger, desc string, t1 T1, t2 T2, t3 T3, t4 T4, t5 T5, t6 T6, job func(T1, T2, T3, T4, T5, T6)) { //nolint:lll
	if job == nil {
		return
	}

	go func() {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))
			}
		}()

		job(t1, t2, t3, t4, t5, t6)
	}()
}

func Go3E[T1, T2, T3 any](logger log.Logger, desc string, t1 T1, t2 T2, t3 T3, job func(T1, T2, T3) error) {
	if job == nil {
		return
	}

	go func() {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))
			}
		}()

		if err := job(t1, t2, t3); err != nil {
			logger.Error(desc, zap.Error(err))
		}
	}()
}

func GoWithRestart(logger log.Logger, desc string, job func()) {
	if job == nil {
		return
	}

	var (
		wrapJob func()
	)

	wrapJob = func() {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))

				wrapJob()
			}
		}()

		job()
	}

	go wrapJob()
}

/*
Go1 方法说明
参数:
*	logger	log.Logger	参数1
*	desc  	string    	参数2
*	t     	T         	参数3
*	job   	func(T)   	参数4
返回值:
*/
func Go1WithRestart[T any](logger log.Logger, desc string, t T, job func(T)) {
	if job == nil {
		return
	}

	var (
		wrapJob func(T)
	)

	wrapJob = func(t2 T) {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))

				wrapJob(t2)
			}
		}()

		job(t2)
	}

	go wrapJob(t)
}

func Go2WithRestart[T1, T2 any](logger log.Logger, desc string, t1 T1, t2 T2, job func(T1, T2)) {
	if job == nil {
		return
	}

	var (
		wrapJob func(T1, T2)
	)

	wrapJob = func(t1 T1, t2 T2) {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))

				wrapJob(t1, t2)
			}
		}()

		job(t1, t2)
	}

	go wrapJob(t1, t2)
}

func Go3WithRestart[T1, T2, T3 any](logger log.Logger, desc string, t1 T1, t2 T2, t3 T3, job func(T1, T2, T3)) {
	if job == nil {
		return
	}

	var (
		wrapJob func(T1, T2, T3)
	)

	wrapJob = func(t1 T1, t2 T2, t3 T3) {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))

				wrapJob(t1, t2, t3)
			}
		}()

		job(t1, t2, t3)
	}

	go wrapJob(t1, t2, t3)
}

func Go4WithRestart[T1, T2, T3, T4 any](logger log.Logger, desc string, t1 T1, t2 T2, t3 T3, t4 T4, job func(T1, T2, T3, T4)) {
	if job == nil {
		return
	}

	var (
		wrapJob func(T1, T2, T3, T4)
	)

	wrapJob = func(t1 T1, t2 T2, t3 T3, t4 T4) {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))

				wrapJob(t1, t2, t3, t4)
			}
		}()

		job(t1, t2, t3, t4)
	}

	go wrapJob(t1, t2, t3, t4)
}

func Go5WithRestart[T1, T2, T3, T4, T5 any](logger log.Logger, desc string, t1 T1, t2 T2, t3 T3, t4 T4, t5 T5, job func(T1, T2, T3, T4, T5)) { //nolint:lll
	if job == nil {
		return
	}

	var (
		wrapJob func(T1, T2, T3, T4, T5)
	)

	wrapJob = func(t1 T1, t2 T2, t3 T3, t4 T4, t5 T5) {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))

				wrapJob(t1, t2, t3, t4, t5)
			}
		}()

		job(t1, t2, t3, t4, t5)
	}

	go wrapJob(t1, t2, t3, t4, t5)
}

func Go6WithRestart[T1, T2, T3, T4, T5, T6 any](logger log.Logger, desc string, t1 T1, t2 T2, t3 T3, t4 T4, t5 T5, t6 T6, job func(T1, T2, T3, T4, T5, T6)) { //nolint:lll
	if job == nil {
		return
	}

	var (
		wrapJob func(T1, T2, T3, T4, T5, T6)
	)

	wrapJob = func(t1 T1, t2 T2, t3 T3, t4 T4, t5 T5, t6 T6) {
		defer func() {
			if x := recover(); x != nil {
				logger.Error(`遇到panic`, zap.String(`描述`, desc), zap.Any(`panic`, x), zap.Stack(`堆栈`))

				wrapJob(t1, t2, t3, t4, t5, t6)
			}
		}()

		job(t1, t2, t3, t4, t5, t6)
	}

	go wrapJob(t1, t2, t3, t4, t5, t6)
}

/*
Concurrent 并发处理，数据通过ch传递，并发max个线程，每个线程执行一次
参数:
*	logger	log.Logger                    	日志器
*	desc  	string                        	操作描述
*	max   	int                           	并发数量
*	ch    	chan *WithContext[T]          	参数channel
*	op    	func(context.Context, T) error	并发的方法
返回值:
*/
func Concurrent[T any](logger log.Logger, desc string, max int, ch chan *WithContext[T], op func(context.Context, T) error) {
	for i := 0; i < max; i++ {
		Go1WithRestart(logger, desc, ch, func(c chan *WithContext[T]) {
			for item := range c {
				if err := op(item.ctx, item.data); err != nil {
					logger.Error(`执行错误`, zap.String(`任务`, desc), zap.Any(`data`, item.data))
				}

				WgDone(item.wg)
			}
		})
	}
}

func WgDone(wg *sync.WaitGroup) {
	if wg == nil {
		return
	}

	wg.Done()
}

// WithContext 泛型类型，任意类型，携带ctx 和可能的wg
type WithContext[T any] struct {
	ctx  context.Context
	data T
	wg   *sync.WaitGroup
}

func NewWithContext[T any](ctx context.Context, data T, wg *sync.WaitGroup) *WithContext[T] {
	return &WithContext[T]{ctx: ctx, data: data, wg: wg}
}

// ConcurrentResult 并发的返回值
type ConcurrentResult[OUTPUT, INPUT any] struct {
	err  error  // 错误
	data OUTPUT // 输出
	arg  INPUT  // 输入
}

func (c ConcurrentResult[OUTPUTT, INPUT]) Err() error {
	return c.err
}

func (c ConcurrentResult[OUTPUTT, INPUT]) Data() OUTPUTT {
	return c.data
}

func (c ConcurrentResult[OUTPUTT, INPUT]) Arg() INPUT {
	return c.arg
}

/*
ConcurrentWithWaitGroup 使用sync.WaitGroup 并发
模板参数:
* INPUT           any                                                 任意输入
* OUTPUT          any                                                 任意输出
参数:
*	ctx           	context.Context                                   	上下文
*	slice         	[]INPUT                                           	用于遍历的输入
*	recoverProcess	func(any)                                         	用于处理panic的recover,不能为空
*	op            	func(context.Context, INPUT) (OUTPUT, error)      	处理方法，处理输入，返回输出和错误
*	process       	func(result *ConcurrentResult[OUTPUT, INPUT]) bool	处理返回结果，返回值的bool,表示skip,true 则不遍历，false 则遍历
*	async         	bool                                              	是否异步，false 表示同步，true 表示异步，主要影响传递的context
返回值:
*/
func ConcurrentWithWaitGroup[INPUT, OUTPUT any](ctx context.Context, slice []INPUT, recoverProcess func(any), op func(context.Context, INPUT) (OUTPUT, error), process func(result *ConcurrentResult[OUTPUT, INPUT]) bool, async bool) {
	var (
		wg                = &sync.WaitGroup{}
		ch                = make(chan *ConcurrentResult[OUTPUT, INPUT], len(slice))
		concurrentContext = ctx
	)

	if async {
		concurrentContext = context.WithoutCancel(ctx)
	}

	for i := range slice {
		wg.Add(1)

		go func() {
			defer func() {
				if x := recover(); x != nil {
					recoverProcess(x)
				}

				WgDone(wg)
			}()

			result, err := op(concurrentContext, slice[i])

			ch <- &ConcurrentResult[OUTPUT, INPUT]{
				err:  err,
				data: result,
				arg:  slice[i],
			}
		}()
	}

	wg.Wait()

	close(ch)

	for v := range ch {
		if process(v) {
			break
		}
	}
}

type CounterWithChannel[T any] struct {
	counter *atomic.Int64
	channel chan T
	once    *sync.Once
}

func NewCounterWithChannel[T any](initCapacity int) *CounterWithChannel[T] {
	return &CounterWithChannel[T]{
		counter: atomic.NewInt64(0),
		channel: make(chan T, initCapacity),
		once:    &sync.Once{},
	}
}

func (c *CounterWithChannel[T]) GetChannel() chan T {
	return c.channel
}

func (c *CounterWithChannel[T]) Start() {
	c.counter.Inc()
}

func (c *CounterWithChannel[T]) Finish() {
	c.counter.Dec()

	if c.counter.Load() == 0 && c.channel != nil {
		c.once.Do(func() {
			close(c.channel)
		})
	}
}

func (c *CounterWithChannel[T]) Wait(process func(T) error) error {
	for item := range c.channel {
		if err := process(item); err != nil {
			return err
		}
	}

	return nil
}
