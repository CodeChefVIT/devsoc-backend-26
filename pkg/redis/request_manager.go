package redis

import (
	"fmt"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/redis/go-redis/v9"
)

var (
	RequestManager *redis.Client
)

func InitRequestManager() {
	addr := utils.Config.RedisHost + ":" + utils.Config.RedisPort
	fmt.Println("REDIS ADDR =", addr)

	RequestManager = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: utils.Config.RedisPassword,
		DB:       1,
	})

	if err := RequestManager.Ping(Ctx).Err(); err != nil {
		panic("Redis connection failed: " + err.Error())
	}

	fmt.Println("Redis connected successfully")
}
