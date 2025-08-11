package initialize

import (
	"github.com/bawgitne/TranslayExten/global"
	"github.com/bawgitne/TranslayExten/pkg/logger"
)

func InitLogger() {
	global.Logger = logger.NewLogger(global.Config.Logger)
}
