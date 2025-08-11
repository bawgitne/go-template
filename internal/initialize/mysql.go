package initialize

import (
	"fmt"
	"time"

	"github.com/bawgitne/TranslayExten/global"
	"github.com/bawgitne/TranslayExten/internal/po"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func checkErrorPanic(err error, errString string) {
	if err != nil {
		global.Logger.Error(errString, zap.Error(err))
		panic(err)
	}
}

func InitMysql() {
	m := global.Config.Mysql
	dsn := "%s:%s@tcp(%s:%v)/%s?charset=utf8mb4&parseTime=True&loc=Local"
	s := fmt.Sprintf(dsn, m.Username, m.Password, m.Host, m.Port, m.Dbname)
	db, err := gorm.Open(mysql.Open(s), &gorm.Config{
		SkipDefaultTransaction: false,
	})
	checkErrorPanic(err, "connect mysql fail")
	global.Logger.Info("connect mysql successully")
	global.Mdb = db
	SetPool()
	migrateTables()
}

func SetPool() {
	m := global.Config.Mysql
	sqlDb, err := global.Mdb.DB()
	if err != nil {
		fmt.Println("mysql error:", err)
	}
	sqlDb.SetConnMaxIdleTime(time.Duration(m.MaxIdleConns))
	sqlDb.SetConnMaxLifetime(time.Duration(m.ConnMaxLifetime))
	sqlDb.SetMaxOpenConns(m.MaxOpenConns)
}

func migrateTables() {
	err := global.Mdb.AutoMigrate(
		&po.Role{},
		&po.User{},
	)
	if err != nil {
		global.Logger.Error("migrate fail", zap.Error(err))
		panic(err)
	}
}
