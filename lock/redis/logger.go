package redis

// 包含了日志的相关定义

import (
	"context"
	"fmt"

	"github.com/fighterlyt/log"
	"go.uber.org/zap"
)

// Logger 日志器接口
type Logger interface {
	// Infof Info日志，参数分别为上下文、格式化输出的格式化、格式化输出的值
	Infof(context.Context, string, ...interface{})
	// Warnf Info日志，参数分别为上下文、格式化输出的格式化、格式化输出的值
	Warnf(context.Context, string, ...interface{})
	// Errorf Info日志，参数分别为上下文、格式化输出的格式化、格式化输出的值
	Errorf(context.Context, string, ...interface{})
}

// noopLogger 什么也不做的日志器
type noopLogger struct {
}

func (n noopLogger) Infof(_ context.Context, _ string, _ ...interface{}) {

}

func (n noopLogger) Warnf(_ context.Context, _ string, _ ...interface{}) {
}

func (n noopLogger) Errorf(_ context.Context, _ string, _ ...interface{}) {
}

type logger struct {
	*zap.Logger
	warpLogger log.Logger
}

func NewLogger(logLogger *zap.Logger) Logger {
	return logger{
		Logger: logLogger,
	}
}

func NewWrapLogger(logLogger log.Logger) Logger {
	return logger{
		warpLogger: logLogger,
	}
}

func (l logger) Infof(_ context.Context, format string, data ...interface{}) {
	if l.warpLogger != nil {
		l.warpLogger.Info(fmt.Sprintf(format, data...))
		return
	}

	l.Logger.Info(fmt.Sprintf(format, data...))
}

func (l logger) Warnf(_ context.Context, format string, data ...interface{}) {
	if l.warpLogger != nil {
		l.warpLogger.Warn(fmt.Sprintf(format, data...))
		return
	}

	l.Logger.Warn(fmt.Sprintf(format, data...))
}
func (l logger) Errorf(_ context.Context, format string, data ...interface{}) {
	if l.warpLogger != nil {
		l.warpLogger.Error(fmt.Sprintf(format, data...))
		return
	}

	l.Logger.Error(fmt.Sprintf(format, data...))
}
