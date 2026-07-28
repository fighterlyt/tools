package redis

// 类型定义

import (
	"context"
	"time"

	"github.com/go-redsync/redsync/v4"
	"go.uber.org/zap"
)

// Locker 接口，分布式锁管理器，用于生成分布式锁
type Locker interface {
	GetMutex(key string, expire time.Duration, options []Option, redsyncOptions ...redsync.Option) (Mutex, error)
	GetMutexAndLock(ctx context.Context, key string, expire time.Duration, options []Option, redsyncOptions ...redsync.Option) (mutex Mutex, err error)
	TryLock(ctx context.Context, key string, expire time.Duration, options []Option, redsyncOptions ...redsync.Option) (Mutex, error)
}

// Mutex 分布式锁
type Mutex interface {
	Lock(ctx context.Context) error
	LockUntilSuccess(ctx context.Context) error
	Unlocker
	UnLockWithoutError(ctx context.Context, logger *zap.Logger, data string)
	Valid() (bool, error)
	TryLock(ctx context.Context) (locked bool, err error)
}

type Unlocker interface {
	UnLock(ctx context.Context) error
}
