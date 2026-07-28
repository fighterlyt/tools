package codeGenerator //nolint:stylecheck // 名称

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/fighterlyt/log"
	"github.com/fighterlyt/tools/helpers"
	"go.uber.org/atomic"
)

// CodeKind Code类型
type CodeKind string

func (c CodeKind) Value() string {
	return string(c)
}

const (
	Alphabet = `abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ`
)

type CodeGenerator interface {
	Generate(kind CodeKind) string
	Start()
	Stop()
}

type CounterGenerator struct {
	logger   log.Logger
	counter  *atomic.Int64
	unixMill *atomic.Int64
	finishCh chan struct{}
	alphabet string
	decimal  int64
}

func NewCounterGenerator(logger log.Logger, alphabet string) (generator *CounterGenerator, err error) {
	if len(alphabet) == 0 {
		return nil, errors.New(`字符表不能为空`)
	}

	return &CounterGenerator{
		counter:  &atomic.Int64{},
		unixMill: &atomic.Int64{},
		alphabet: alphabet,
		decimal:  int64(len(alphabet)),
		finishCh: make(chan struct{}, 1),
		logger:   logger,
	}, nil
}

func (c *CounterGenerator) Start() {
	ticker := time.NewTicker(time.Millisecond)

	helpers.Go(c.logger, `id生成器`, func() {
		for {
			select {
			case <-c.finishCh:
				ticker.Stop()

				return
			case <-ticker.C:
				c.unixMill.Store(time.Now().UnixMilli())
			}
		}
	})
}

func (c *CounterGenerator) Stop() {
	if c.finishCh != nil {
		close(c.finishCh)
		c.finishCh = nil
	}
}

func (c *CounterGenerator) Generate(kind CodeKind) string {
	var (
		counter = c.counter.Add(1)
		value   = c.unixMill.Load()*1e6 + counter
		builder = &strings.Builder{}
	)

	for value >= c.decimal {
		reminder := value / c.decimal
		value -= reminder * c.decimal

		_, _ = fmt.Fprintf(builder, `%d`, reminder)
	}

	_, _ = fmt.Fprintf(builder, `%d`, value)

	return kind.Value() + builder.String()
}
