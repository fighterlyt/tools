package helpers

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestGoWithRestart(t *testing.T) {
	GoWithRestart(testLogger, `测试`, func() {
		println(`准备panic`)
		time.Sleep(time.Second)
		panic(`特意`)
	})

	time.Sleep(time.Minute)
}

func TestNewWithContext(t *testing.T) {
	ch := make(chan *WithContext[*testData], 10)

	count := 10000
	wg := &sync.WaitGroup{}

	wg.Add(count)

	Concurrent(testLogger, `测试`, 10, ch, func(ctx context.Context, data *testData) error {
		time.Sleep(time.Millisecond * 1)

		return nil
	})

	for i := 0; i < count; i++ {
		ch <- NewWithContext[*testData](context.TODO(), &testData{}, wg)
	}

	wg.Wait()
}

type testData struct{}
