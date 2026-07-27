package gorm_test

import (
	"context"
	"testing"

	"git.aaaahhj.cn/xg/base.git/config"
	gormHelpers "github.com/fighterlyt/helpers/gorm"
	"github.com/fighterlyt/log"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

var (
	mysqlConfigFirst = &config.MysqlConfig{
		Charset:     "utf8mb4",
		Host:        "localhost",
		Port:        ":3306",
		Username:    "root",
		Password:    "password",
		Database:    "multi1",
		MaxIdle:     0,
		MaxConn:     0,
		MaxLifeTime: 0,
		MaxIdleTime: 0,
		Slow:        0,
	}
	mysqlConfigSecond = &config.MysqlConfig{
		Charset:     "utf8mb4",
		Host:        "localhost",
		Port:        ":3306",
		Username:    "root",
		Password:    "password",
		Database:    "multi2",
		MaxIdle:     0,
		MaxConn:     0,
		MaxLifeTime: 0,
		MaxIdleTime: 0,
		Slow:        0,
	}
	db            *gorm.DB
	err           error
	testLogger, _ = log.NewEasyLogger(true, false, ``, ``)
)

func TestMultiDB(t *testing.T) {
	var (
		dsns = map[string]*config.MysqlConfig{
			`first`:  mysqlConfigFirst,
			`second`: mysqlConfigSecond,
		}
		dbs = make(map[string]*gorm.DB, len(dsns))
	)

	for key, cfg := range dsns {
		db, err = cfg.BuildAndConnect(testLogger, nil)
		require.NoError(t, err, cfg)

		dbs[key] = db
	}

	gormHelpers.SetGetDBS(func(s string) (*gorm.DB, bool) {
		db, ok := dbs[s]

		return db, ok
	})

	dbServ := gormHelpers.NewDBServ(nil, &TestMultiDBData{}, `A`)

	ctx := context.Background()

	ctx = dbServ.Resolver.SetName(ctx, `first`)

	require.NoError(t, dbServ.AutoMigrate(ctx))

	ctx = dbServ.Resolver.SetName(ctx, `second`)

	require.NoError(t, dbServ.AutoMigrate(ctx))
}

type TestMultiDBData struct {
	A string
}

func (TestMultiDBData) TableName() string {
	return `test`
}
