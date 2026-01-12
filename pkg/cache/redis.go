package cache

import (
	"ComeGO/pkg/config"
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

var redisClient *redis.Client

// GetRedis 全局使用获取 redis 实例
func GetRedis() *redis.Client {
	if redisClient == nil {
		panic("redis 实例未初始化")
	}
	return redisClient
}

func NewRedis(conf *config.Config, logger *zap.Logger) *redis.Client {
	redisConf := conf.Redis
	if conf.Redis.Addr == "" {
		return nil
	}
	redisClient = redis.NewClient(&redis.Options{
		Addr:     redisConf.Addr, // Redis 服务器地址
		Password: redisConf.Password,
		DB:       redisConf.DB,
	})
	ping := redisClient.Ping(context.Background())

	if ping.Err() != nil {
		panic(ping.Err())
	}
	logger.Named("redis").Debug(fmt.Sprintf("成功连接至%s", redisConf.Addr))
	return redisClient
}
