package db

import (
	"ComeGO/pkg/config"
	"ComeGO/pkg/logger/l"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	logger2 "gorm.io/gorm/logger"
	"moul.io/zapgorm2"
)

var DB *gorm.DB

func NewDataBase(conf *config.Config, logger *zap.Logger) *gorm.DB {
	dbConf := conf.Database
	zapLog := zapgorm2.New(logger)
	if conf.App.Env == "dev" {
		//慢查询日志时间, 用于网速低的远程云服务器开发
		zapLog.SlowThreshold = time.Second
	}
	zapLog.LogMode(logger2.Info)
	if dbConf.DSN == "" {
		panic("数据库为空")
	}
	var dialector gorm.Dialector
	if dbConf.Driver == "postgres" {
		dialector = postgres.Open(dbConf.DSN)
	} else {
		dialector = mysql.Open(dbConf.DSN)
	}
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: zapLog,
	})
	if err != nil {
		errStr := strings.ToLower(err.Error())
		if strings.Contains(errStr, "invalid connection") ||
			strings.Contains(errStr, "connection refused") ||
			strings.Contains(errStr, "no such host") ||
			strings.Contains(errStr, "can't connect to mysql server") {
			l.Error("数据库连接失败, 1秒后重试", zap.String("error", err.Error()))
			time.Sleep(1 * time.Second)
			db, err = gorm.Open(mysql.Open(dbConf.DSN), &gorm.Config{
				Logger: zapLog,
			})
			if err != nil {
				panic(err)
			}
		} else {
			panic(err)
		}
	}
	l.Info("数据库连接成功")
	DB = db
	return DB
}
