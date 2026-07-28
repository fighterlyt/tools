package config

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/fighterlyt/log"
	"github.com/fighterlyt/tools/helpers"
	"github.com/fighterlyt/tools/helpers/codeGenerator"
	gin2 "github.com/fighterlyt/tools/helpers/gin"
	"github.com/fighterlyt/tools/viper/nacos"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"go.uber.org/zap/zapcore"
	"gorm.io/gorm"
)

const (
	mysqlLoggerSkip = 2
)

var (
	skipSections = make(map[string]struct{}, 10)
)

const (
	SectionLogger   = `logger`
	SectionLogLevel = `logLevel`
	SectionBase     = `base`
	SectionHTTP     = `http`
	SectionMYSQL    = `mysql`
	SectionRedis    = `redis`
)

type Config struct {
	Base     BaseConfig `toml:"Cfg"`
	LogLevel LogLevel
	Extend   map[string]any
	Cfg      *viper.Viper
	Remote   *viper.Viper
	LogCfg   log.Config
	HTTP     HTTPConfig  `toml:"http"`
	Redis    RedisConfig `toml:"redis"`
	Mysql    MysqlConfig `toml:"mysql"`
}

func NewConfig(extend map[string]any) *Config {
	return &Config{Extend: extend}
}

func SetSKipSection(sectionNames ...string) {
	for _, sectionName := range sectionNames {
		skipSections[sectionName] = struct{}{}
	}
}

func (c *Config) Read(options nacos.Option, nacosName string) error {
	var (
		sections = map[string]any{
			SectionLogger:   &c.LogCfg,
			SectionLogLevel: &c.LogLevel,
			SectionBase:     &c.Base,
			SectionHTTP:     &c.HTTP,
			SectionMYSQL:    &c.Mysql,
			SectionRedis:    &c.Redis,
		}
	)

	for k := range c.Extend {
		sections[k] = c.Extend[k]
	}

	nacosSections, err := c.buildNacosSections(sections, nacosName)

	if err != nil {
		return errors.Wrap(err, `构建配置章节`)
	}

	if err = NewNacos(options, nacosSections...).Build(); err != nil {
		return errors.Wrap(err, `从nacos 读取配置`)
	}

	return nil
}

func (c *Config) buildNacosSections(sections map[string]any, nacosName string) (result []*nacos.Section, err error) {
	result = make([]*nacos.Section, 0, len(sections))

	for k := range sections {
		if k == `` || sections[k] == nil || reflect.TypeOf(sections[k]).Kind() != reflect.Ptr || reflect.ValueOf(sections[k]).IsNil() {
			return nil, fmt.Errorf(`章节[%s]不能为空，且值必须是非空指针`, k)
		}

		if _, exist := skipSections[k]; exist {
			continue
		}

		result = append(result, &nacos.Section{
			Title: k,
			Name:  nacosName,
			Value: sections[k],
		})
	}

	return result, nil
}
func (c *Config) Build(ctx context.Context) (res *Resource, err error) {
	res = &Resource{
		logLevel: c.LogLevel,
		cfg:      c,
	}

	if res.logger, err = c.buildLogger(); err != nil {
		return nil, errors.Wrap(err, `构建日志器`)
	}

	tmpLogger := deriveLogger(res.logger, `gin`, res.logLevel)

	if res.engine, res.router, res.godRouter, err = c.HTTP.build(tmpLogger, nil); err != nil { //nolint:contextcheck //底层都是中间件，不需要外部传入CTX
		return nil, errors.Wrap(err, `构建HTTP`)
	}

	tmpLogger = deriveLogger(res.logger, `mysql`, res.logLevel)

	if res.db, err = c.Mysql.build(tmpLogger, res.logLevel.Specific); err != nil {
		return nil, errors.Wrap(err, `构建mysql`)
	}

	tmpLogger = deriveLogger(res.logger, `gin`, res.logLevel)

	if res.redisClient, err = c.Redis.Build(ctx, tmpLogger); err != nil {
		return nil, errors.Wrap(err, `构建redis`)
	}

	return res, nil
}

func (c *Config) buildLogger() (logger log.Logger, err error) {
	c.LogCfg.Service = c.Base.Service

	c.LogCfg.HideConsole = !helpers.IsLocal()
	c.LogCfg.JSON = !helpers.IsLocal()

	if logger, err = c.LogCfg.Build(); err != nil {
		return nil, errors.Wrapf(err, `构建日志器`)
	}

	return logger, nil
}

var (
	httpDefaultNonGzip = []string{`metrics`, pprof.DefaultPrefix}
)

type BaseConfig struct {
	Location *Location `toml:"location"`
	Service  string    `toml:"service"`
}

type Resource struct {
	cfg         *Config
	engine      *gin.Engine
	router      gin.IRouter
	godRouter   gin.IRouter
	db          *gorm.DB
	redisClient *redis.Client
	logger      log.Logger
	logLevel    LogLevel
}

func (r Resource) Cfg() *Config {
	return r.cfg
}

func (r Resource) Engine() *gin.Engine {
	return r.engine
}

func (r Resource) Router() gin.IRouter {
	return r.router
}

func (r Resource) GodRouter() gin.IRouter {
	return r.godRouter
}

func (r Resource) DB() *gorm.DB {
	return r.db
}

func (r Resource) RedisClient() *redis.Client {
	return r.redisClient
}

func (r Resource) Logger() log.Logger {
	return r.logger
}

func (r Resource) LogLevel() LogLevel {
	return r.logLevel
}

func (r Resource) BaseResource(key string, generator codeGenerator.CodeGenerator) *BaseResource {
	return NewBaseResource(
		gin2.NewGroupHandler(key, r.engine.Group(``)),
		deriveLogger(r.logger, key, r.logLevel),
		generator, r.RedisClient(), r.DB())
}

// LogLevel 日志级别
type LogLevel struct {
	Specific map[string]zapcore.Level `json:"specific" toml:"specific" yaml:"specific"`
	Default  zapcore.Level            `json:"default" toml:"default" yaml:"default"`
}

func (l LogLevel) GetLevel(key string) zapcore.Level {
	if _, exist := l.Specific[key]; exist {
		return l.Specific[key]
	}

	return l.Default
}

func deriveLogger(logger log.Logger, module string, logLevel LogLevel) log.Logger {
	return logger.Derive(module).SetLevel(logLevel.GetLevel(module))
}

type Location struct {
	*time.Location
}

func (l *Location) UnmarshalTOML(data interface{}) error {
	var (
		err error
	)

	switch value := data.(type) {
	case int:
		l.Location = time.FixedZone(`utc`, value)
		return nil
	case string:
		l.Location, err = time.LoadLocation(value)

		return err
	default:
		return fmt.Errorf(`不支持的类型[%s]`, reflect.TypeOf(data).String())
	}
}
