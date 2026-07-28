package config

import (
	"context"
	"fmt"

	"github.com/fighterlyt/log"
	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
)

func NewRedisLogger(logger log.Logger) *RedisLogger {
	return &RedisLogger{logger: logger}
}

// RedisLogger  实现了redis.Hook
type RedisLogger struct {
	logger log.Logger
}

func (r RedisLogger) Printf(_ context.Context, format string, v ...interface{}) {
	r.logger.Info(fmt.Sprintf(format, v...))
}

type RedisConfig struct {
	Host        string `toml:"host"`
	Port        string `toml:"port"`
	Password    string `toml:"password"`
	DB          int    `toml:"db"`
	MinIdleConn int    `toml:"minIdleConn"`
	PoolSize    int    `toml:"poolSize"` // 连接池大小
}

func (r RedisConfig) Build(ctx context.Context, logger log.Logger) (rdb *redis.Client, err error) {
	if r.Host == `` {
		return nil, nil
	}

	redis.SetLogger(NewRedisLogger(logger))

	rdb = redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s%s", r.Host, r.Port),
		Password:     r.Password,
		DB:           r.DB,
		MinIdleConns: r.MinIdleConn,
		PoolSize:     r.PoolSize,
	})

	if _, err = rdb.Ping(ctx).Result(); err != nil {
		return nil, errors.Wrap(err, `链接redis失败`)
	}

	return rdb, nil
}

func (r RedisConfig) Copy() *RedisConfig {
	return &RedisConfig{
		Host:        r.Host,
		Port:        r.Port,
		Password:    r.Password,
		DB:          r.DB,
		MinIdleConn: r.MinIdleConn,
		PoolSize:    r.PoolSize,
	}
}
