package store

import (
	"context"
	"github.com/difyz9/go_fx_template/internal/core/types"

	"github.com/go-redis/redis/v8"
)

// NewRedis 创建Redis连接
func NewRedis(config *types.AppConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     config.Redis.GetRedisAddr(),
		Password: config.Redis.Password,
		DB:       config.Redis.DB,
	})

	// 测试连接
	_, err := client.Ping(context.Background()).Result()
	if err != nil {
		return nil, err
	}

	return client, nil
}
