package db

import (
	"context"
	"github.com/nitishm/go-rejson/v4"
	"github.com/redis/go-redis/v9"
	"zeroiot/conf"
)

type RedisClient struct {
	Client *redis.Client
	Rh     *rejson.Handler
}

func NewRedisClient(c *conf.Config) *RedisClient {
	rdb := redis.NewClient(&redis.Options{
		Addr:     c.Db.Redis.Addr,
		Password: c.Db.Redis.Password,
		DB:       c.Db.Redis.DB,
	})

	ctx := context.Background()
	rh := rejson.NewReJSONHandler()
	rh.SetGoRedisClientWithContext(ctx, rdb)
	return &RedisClient{
		Client: rdb,
		Rh:     rh,
	}
}
