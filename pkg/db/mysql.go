package db

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"zeroiot/conf"
	"zeroiot/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func NewGormDB(conf *conf.Config) (*gorm.DB, func(), error) {

	cfg := conf.Db.Mysql
	connString := fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=True", cfg.UserName, cfg.Password, cfg.Addr, cfg.DB)

	db, err := gorm.Open(mysql.Open(connString))
	// Error
	if connString == "" || err != nil {
		return nil, nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}

	cleanFunc := func() {
		err := sqlDB.Close()
		if err != nil {
			logrus.Errorf("Gorm db close error: %s", err.Error())
		}
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, cleanFunc, err
	}

	//设置连接池
	sqlDB.SetMaxIdleConns(10)
	//打开
	sqlDB.SetMaxOpenConns(20)

	if conf.Debug {
		migration(db)
	}
	return db, cleanFunc, nil
}

func migration(db *gorm.DB) {
	// 自动迁移模式
	_ = db.AutoMigrate(&model.Product{})
}
