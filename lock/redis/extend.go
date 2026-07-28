package redis

// 自动续期
import "time"

const (
	// DefaultRateInAutoExtend 默认的续期时间点
	DefaultRateInAutoExtend = 90
	// NonLimitExtendDuration 无限的续期
	NonLimitExtendDuration = 0
)

var (
	defaultStrategy = NewAutoExtendStrategy(NonLimitExtendDuration, DefaultRateInAutoExtend)
	// nonExtendStrategy 不续期策略
	nonExtendStrategy = NewAutoExtendStrategy(-1, 0)
	// NonExtend 不续期
	NonExtend, _ = AutoExtend(nonExtendStrategy)
)

// AutoExtendStrategy 自动续期策略
type AutoExtendStrategy struct {
	duration time.Duration // 续期总时长,<0 表示不续期，0表示不限制
	rate     int64         // 续期比例，如果值为90，表示当时间消耗了90/100, 那就续期,如果<=0 或者>=100,那么将使用默认值
}

/*
NewAutoExtendStrategy 新建自动续期策略,查看文档
参数:
*	duration           	time.Duration      	自动续期总时长(包含了第一次获得的时长)
*	rate               	int64               比例，基于100%
返回值:
*	*AutoExtendStrategy	*AutoExtendStrategy	返回值1
*/
func NewAutoExtendStrategy(duration time.Duration, rate int64) *AutoExtendStrategy {
	if rate <= 0 || rate >= 100 {
		rate = DefaultRateInAutoExtend
	}

	return &AutoExtendStrategy{duration: duration, rate: rate}
}

/*
Validate 校验规则是否有冲突
参数:
返回值:
*	error	error
*/
func (a AutoExtendStrategy) Validate() error {
	return nil
}

func (a AutoExtendStrategy) ForbidExtend() bool {
	return a.duration < 0
}

func (a AutoExtendStrategy) NeedExtend(start time.Time) bool {
	if a.duration < 0 {
		return false
	}

	if a.duration == NonLimitExtendDuration {
		return true
	}

	return time.Since(start) < a.duration
}

func (a AutoExtendStrategy) finish(start time.Time) *time.Timer {
	if a.duration < 0 { // 禁止，nil
		return nil
	}

	if a.duration == NonLimitExtendDuration { // 不限制，nil
		return nil
	}

	until := time.Until(start.Add(a.duration))

	return time.NewTimer(until)
}

func AutoExtend(strategy *AutoExtendStrategy) (option Option, err error) {
	if strategy == nil {
		strategy = defaultStrategy
	}

	if err = strategy.Validate(); err != nil {
		return nil, err
	}

	return OptionFunc(func(m *mutex) {
		m.extend = strategy
	}).Apply, nil
}
