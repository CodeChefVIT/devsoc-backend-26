package redis

import (
	"fmt"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/redis/go-redis/v9"
)

var (
	RequestManager *redis.Client
)

func InitRequestManager() error {
	addr := utils.Config.RedisHost + ":" + utils.Config.RedisPort
	fmt.Println("REDIS ADDR =", addr)

	RequestManager = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: utils.Config.RedisPassword,
		DB:       1,
	})

	if err := RequestManager.Ping(utils.ServerContext()).Err(); err != nil {
		return fmt.Errorf("Could not initialize redis request manager: %w", err)
	}

	fmt.Println("Redis connected successfully")
	return nil
}

func CloseRequestManager() error {
	if RequestManager != nil {
		return RequestManager.Close()
	}
	return nil
}
