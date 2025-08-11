package initialize

import (
	"fmt"

	"github.com/bawgitne/TranslayExten/global"
	"go.uber.org/zap"
)

func Run() {
	LoadCongig()
	fmt.Println("Loading configuration mysql", global.Config.Mysql.Username)
	InitLogger()
	global.Logger.Info("ok roi do dcm may", zap.String("ok", "hello"))
	InitMysql()
	InitRedis()

	r := InitRouter()

	r.Run(":8082")
}
