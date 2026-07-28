package config

import (
	"github.com/fighterlyt/log"
	"github.com/fighterlyt/tools/helpers/codeGenerator"
	gin2 "github.com/fighterlyt/tools/helpers/gin"
	redisLocker "github.com/fighterlyt/tools/lock/redis"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type BaseResource struct {
	apiHandler                  gin2.GroupHandler  // 前台句柄
	bossAPIHandler              gin2.GroupHandler  // 后台句柄
	log.Logger                                     // 日志器
	codeGenerator.CodeGenerator                    // code 生成
	rds                         *redis.Client      // redis
	db                          *gorm.DB           // mysql
	locker                      redisLocker.Locker // 分布式锁
}

func NewBaseResource(iRouter gin2.GroupHandler, logger log.Logger, generator codeGenerator.CodeGenerator, redisClient *redis.Client, db *gorm.DB) *BaseResource { //nolint:lll
	return &BaseResource{
		apiHandler:     iRouter.Derive(`api`).Derive(iRouter.GetName()),
		bossAPIHandler: iRouter.Derive(`bossapi`).Derive(iRouter.GetName()),
		Logger:         logger,
		db:             db,
		rds:            redisClient,
		CodeGenerator:  generator,
		locker:         redisLocker.NewLocker(redisClient, redisLocker.NewWrapLogger(logger)),
	}
}

func (b *BaseResource) DB() *gorm.DB {
	return b.db
}

func (b *BaseResource) API() gin2.GroupHandler {
	return b.apiHandler
}

func (b *BaseResource) BOSSAPI() gin2.GroupHandler {
	return b.bossAPIHandler
}

func (b *BaseResource) Lock() redisLocker.Locker {
	return b.locker
}

func (b *BaseResource) RDX() *redis.Client {
	return b.rds
}
