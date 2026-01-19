package redis

import (
	"context"
	"fmt"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/redis/go-redis/v9"
)

var (
	Ctx    = context.Background()
	Client *redis.Client
)

func InitRedis() error {
	addr := utils.Config.RedisHost + ":" + utils.Config.RedisPort
	fmt.Println("REDIS ADDR =", addr)

	Client = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: utils.Config.RedisPassword,
		DB:       0,
	})

	if err := Client.Ping(Ctx).Err(); err != nil {
		return fmt.Errorf("Redis connection failed: %w", err)
	}

	fmt.Println("Redis connected successfully")
	return nil
}

func IsKeyMissing(err error) bool {
	return err == redis.Nil
}
