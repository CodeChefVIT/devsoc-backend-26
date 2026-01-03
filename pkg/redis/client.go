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

func InitRedis() {
	addr := utils.Config.RedisHost + ":" + utils.Config.RedisPort
	fmt.Println("REDIS ADDR =", addr)

	Client = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: utils.Config.RedisPassword,
		DB:       0,
	})

	if err := Client.Ping(Ctx).Err(); err != nil {
		panic("Redis connection failed: " + err.Error())
	}

	fmt.Println("Redis connected successfully")
}

func IsKeyMissing(err error) bool {
	return err == redis.Nil
}
