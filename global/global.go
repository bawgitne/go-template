package global

import (
	"github.com/bawgitne/TranslayExten/pkg/logger"
	"github.com/bawgitne/TranslayExten/pkg/setting"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (
	Config setting.Config
	Logger *logger.LoggerZap
	Mdb *gorm.DB
	Rdb *redis.Client
)
