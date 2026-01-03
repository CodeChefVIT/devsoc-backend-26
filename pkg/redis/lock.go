package redis

import (
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrLockBusy = errors.New("resource busy")

func AcquireLock(key string, ttl time.Duration) error {
	ok, err := Client.SetArgs(Ctx, key, "1", redis.SetArgs{
		Mode: "NX",
		TTL:  ttl,
	}).Result()

	if err != nil {
		return err
	}
	if ok != "OK" {
		return ErrLockBusy
	}
	fmt.Println("LOCK SET:", key)
	
	return nil
}

func ReleaseLock(key string) {
	Client.Del(Ctx, key)
	fmt.Println("UNLOCK SET:", key)
}
