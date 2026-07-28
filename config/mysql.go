package config

import (
	"fmt"
	"time"

	"github.com/fighterlyt/log"
	gorm2 "github.com/fighterlyt/tools/gorm"
	"github.com/pkg/errors"
	"go.uber.org/zap/zapcore"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

type MysqlConfig struct {
	Charset     string        `toml:"charset"`
	Host        string        `toml:"host"`        // 地址,空字符串表示不使用
	Port        string        `toml:"port"`        // 端口
	Username    string        `toml:"username"`    // 账号
	Password    string        `toml:"password"`    // 密码
	Database    string        `toml:"database"`    // 数据库名
	MaxIdle     int           `toml:"maxIdle"`     // 最大空闲
	MaxConn     int           `toml:"maxConn"`     // 最大打开
	MaxLifeTime time.Duration `toml:"maxLifeTime"` // 连接的最大有效期
	MaxIdleTime time.Duration `toml:"maxIdleTime"` // 连接的最大空闲
	Slow        time.Duration `toml:"slow"`        // 缓慢
}

func (m MysqlConfig) build(logger log.Logger, logLevel map[string]zapcore.Level) (db *gorm.DB, err error) {
	if m.Host == `` {
		return nil, nil
	}

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s%s)/%s?timeout=5s&charset=%s&parseTime=True&loc=Local&interpolateParams=True",
		m.Username,
		m.Password,
		m.Host,
		m.Port,
		m.Database,
		m.Charset,
	)

	if m.Slow.Microseconds() == 0 {
		m.Slow = time.Second
	}

	var (
		mysqlLogger = gorm2.NewLogger(logger.AddCallerSkip(mysqlLoggerSkip), m.Slow, logLevel)
	)

	if db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		SkipDefaultTransaction:                   true,
		Logger:                                   mysqlLogger,
		DisableForeignKeyConstraintWhenMigrating: true,
		PrepareStmt:                              true,
	}); err != nil {
		return nil, errors.Wrap(err, `gorm.Open`)
	}

	if err = db.Use(
		dbresolver.Register(dbresolver.Config{ /* xxx */ }).
			// SetMaxIdleConns 用于设置连接池中空闲连接的最大数量。
			SetMaxIdleConns(m.MaxIdle).
			// SetMaxOpenConns 设置打开数据库连接的最大数量。
			SetMaxOpenConns(m.MaxConn).
			SetConnMaxIdleTime(m.MaxIdleTime).
			// SetConnMaxLifetime 设置了连接可复用的最大时间。
			SetConnMaxLifetime(m.MaxLifeTime),
	); err != nil {
		return nil, errors.Wrap(err, `use`)
	}

	if err = db.Exec("SET TRANSACTION ISOLATION LEVEL REPEATABLE READ;").Error; err != nil {
		return nil, errors.Wrap(err, `设置事务级别`)
	}

	return db, nil
}
func (m MysqlConfig) dsn(create bool) string {
	if create {
		return fmt.Sprintf(
			"%s:%s@tcp(%s%s)/",
			m.Username,
			m.Password,
			m.Host,
			m.Port,
		)
	}

	return fmt.Sprintf(
		"%s:%s@tcp(%s%s)/%s?timeout=5s&charset=%s&parseTime=True&loc=Local&interpolateParams=True",
		m.Username,
		m.Password,
		m.Host,
		m.Port,
		m.Database,
		m.Charset,
	)
}
func (m MysqlConfig) BuildAndConnect(logger log.Logger, logLevel map[string]zapcore.Level) (db *gorm.DB, err error) {
	if m.Host == `` {
		return nil, nil
	}

	dsn := m.dsn(true)

	if db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{}); err != nil {
		return nil, errors.Wrap(err, `gorm.Open`)
	}

	stmt := fmt.Sprintf(`CREATE DATABASE IF NOT EXISTS  %s ;`, m.Database)

	if err = db.Exec(stmt).Error; err != nil {
		return nil, errors.Wrap(err, `设置事务级别`)
	}

	return m.build(logger, logLevel)
}
