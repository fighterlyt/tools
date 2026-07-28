package redis

// Option 配置参数
type Option func(m *mutex)

// OptionFunc 配置参数方法
type OptionFunc func(*mutex)

// Apply calls f(mutex)
func (f OptionFunc) Apply(mutex *mutex) {
	f(mutex)
}
