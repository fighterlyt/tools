package gorm

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/fighterlyt/log"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/utils"
)

var (
	todo = context.TODO()
)

type Logger struct {
	log.Logger
	slowThreshold time.Duration // 慢查询耗时阈值
	minLevels     map[string]zapcore.Level
	skipPaths     []string
}

func NewLogger(logger log.Logger, slowThreshold time.Duration, minLevel map[string]zapcore.Level, skipPath ...string) logger.Interface {
	targetLogger := &Logger{
		Logger:        logger,
		slowThreshold: slowThreshold,
		minLevels:     minLevel,
		skipPaths:     skipPath,
	}

	targetLogger.AutoSkip()

	return targetLogger
}

func (l *Logger) LogMode(level logger.LogLevel) logger.Interface {
	var targetLevel zapcore.Level

	switch level {
	case logger.Info:
		targetLevel = zapcore.InfoLevel
	case logger.Warn:
		targetLevel = zapcore.WarnLevel
	case logger.Error:
		targetLevel = zapcore.ErrorLevel
	case logger.Silent:
		targetLevel = zapcore.PanicLevel
	}

	l.Logger = l.Logger.SetLevel(targetLevel)

	return l
}

func (l Logger) Info(_ context.Context, msg string, data ...interface{}) {
	l.Logger.Info(fmt.Sprintf(msg, data...))
}

func (l Logger) Warn(_ context.Context, s string, i ...interface{}) {
	l.Logger.Warn(s, zap.Any(`值`, append([]interface{}{utils.FileWithLineNum()}, i...)))
}

func (l Logger) Error(_ context.Context, s string, i ...interface{}) {
	l.Logger.Error(s, zap.Any(`值`, append([]interface{}{utils.FileWithLineNum()}, i...)))
}

func (l Logger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()
	switch {
	case err != nil:
		value := ctx.Value(IgnoreErrorKey)
		if value != nil {
			if ignoreError, ok := value.(error); ok {
				if err == ignoreError {
					return
				}
			}
		}

		value = ctx.Value(IgnoreErrorMsgKey)
		if value != nil {
			if ignoreMsg, ok := value.(string); ok {
				if strings.Contains(err.Error(), ignoreMsg) {
					return
				}
			}
		}

		l.Logger.Error(`执行错误`, zap.String(`错误`, err.Error()), zap.Int64(`影响行数`, rows), zap.Duration(`耗时`, elapsed), zap.String(sqlField, sql))
	case elapsed > l.slowThreshold && l.slowThreshold != 0:
		l.Logger.Warn(`慢查询`, zap.Duration(`阈值`, l.slowThreshold), zap.Int64(`影响行数`, rows), zap.Duration(`耗时`, elapsed), zap.String(sqlField, sql))
	default:
		value := ctx.Value(ModuleKey)
		if value != nil {
			if module, ok := value.(string); ok {
				if _, exist := l.minLevels[module]; !exist {
					return
				}

				switch l.minLevels[module] {
				case zapcore.DebugLevel, zapcore.InfoLevel:
					l.Logger.Info(`执行成功`, zap.Int64(`影响行数`, rows), zap.Duration(`耗时`, elapsed), zap.String(sqlField, sql))
				}
			}
		}
	}
}
func (l Logger) gormFields(msg string, data ...interface{}) []zap.Field {
	return []zap.Field{
		zap.String(`信息`, fmt.Sprintf(msg, data...)),
	}
}

var (
	sqlField = `SQL`
)

type CtxKey string

const (
	IgnoreErrorKey    = CtxKey(`ignoreError`)
	IgnoreErrorMsgKey = CtxKey(`ignoreErrMsg`)
	ModuleKey         = CtxKey(`module`)
)

var (
	gormPackage = filepath.Join("gorm.io", "gorm")
)

func (l *Logger) AutoSkip() {
	for i := 2; i < 15; i++ {
		// 0 对应runtime.Caller()的调用者
		_, file, _, ok := runtime.Caller(i)
		switch {
		case !ok:
		case strings.Contains(file, gormPackage):
		case l.skip(file):
		default:
			l.Logger = l.AddCallerSkip(i + 1) // +1 是因为底层用的是runtime.Callers()
			return
		}
	}
}

func (l *Logger) skip(file string) bool {
	for _, skip := range l.skipPaths {
		if strings.Contains(file, skip) {
			return true
		}
	}

	return false
}
