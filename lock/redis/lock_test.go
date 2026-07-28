package redis

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

var (
	rdb        *redis.Client
	ctx        = context.Background()
	testLocker Locker
	testMutex  Mutex
	err        error
)

func TestNewLocker(t *testing.T) {
	rdb = redis.NewClient(&redis.Options{
		Addr: `localhost:6379`,
	})

	require.NoError(t, rdb.Ping(ctx).Err(), `ping`)

	testLocker = NewLocker(rdb, nil)
}

func TestLocker_TryLock(t *testing.T) {
	TestNewLocker(t)

	var (
		key                     = `1`
		duration                = time.Second * 8
		testTryLockMutex        Mutex
		anotherTestTryLockMutex Mutex
	)

	testMutex, err = testLocker.GetMutexAndLock(ctx, key, duration, nil)
	lockerTime := time.Now()

	require.NoError(t, err, `第一次尝试加锁`)

	defer testMutex.UnLock(ctx)

	sleep := time.Until(lockerTime.Add(duration / 4))
	logf(t, `加锁成功,%s,休眠时长%s`, lockerTime.Format(`2006-01-02 15:04:05.000`), sleep.String())
	// 休眠1/4 tryLock 未报错，未成功
	time.Sleep(sleep)

	logf(t, `休眠结束`)
	testTryLockMutex, err = testLocker.TryLock(ctx, key, duration, nil)
	require.NoError(t, err, `尝试加锁`)

	require.Nil(t, testTryLockMutex, `尝试加锁失败`)

	// 释放后再尝试加锁
	require.NoError(t, testMutex.UnLock(ctx), `解锁`)

	testTryLockMutex, err = testLocker.TryLock(ctx, key, duration, nil)
	require.NoError(t, err, `尝试加锁`)

	require.NotNil(t, testTryLockMutex, `尝试加锁成功`)

	// 未释放，另一个 tryLock
	anotherTestTryLockMutex, err = testLocker.TryLock(ctx, key, duration, nil)
	require.NoError(t, err)

	require.Nil(t, anotherTestTryLockMutex, `另外一个加锁失败`)

	// 释放后，另一个tryLock
	testTryLockMutex.UnLock(ctx)

	anotherTestTryLockMutex, err = testLocker.TryLock(ctx, key, duration, nil)
	require.NoError(t, err)

	require.NotNil(t, anotherTestTryLockMutex, `另外一个加锁失败`)
}

func logf(t *testing.T, format string, v ...interface{}) {
	v = append([]any{time.Now().Format(`2006-01-02 15:04:05.000`)}, v...)

	t.Logf(`%s `+format, v...)
}
