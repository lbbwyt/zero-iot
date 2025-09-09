package db

import (
	"gorm.io/gorm"
	"zeroiot/conf"
)

type Data struct {
	MysqlDB *gorm.DB
	Redis   *RedisClient
}

// NewData .
func NewData(c *conf.Config) (*Data, func(), error) {
	//mysql
	mysqlDb, mysqlCleanUp, err := NewGormDB(c)
	if err != nil {
		return nil, nil, err
	}
	//redis_consumer
	redisDb := NewRedisClient(c)
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() {
		mysqlCleanUp()
	}

	return &Data{
		MysqlDB: mysqlDb,
		Redis:   redisDb,
	}, cleanup, nil
}
