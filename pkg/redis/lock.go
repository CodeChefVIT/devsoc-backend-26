package redis

import (
	"errors"
	"time"
)

var ErrLockBusy = errors.New("wait, Resource busy")

func AcquireLock(key string, ttl time.Duration) error {
	ok, err := Client.SetNX(Ctx, key, "1", ttl).Result()
	if err != nil {
		return err
	}
	if !ok {
		return ErrLockBusy
	}
	return nil
}

func ReleaseLock(key string) {
	Client.Del(Ctx, key)
}
