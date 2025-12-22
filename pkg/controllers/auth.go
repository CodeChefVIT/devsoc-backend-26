package controllers

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
)

func SendOTP(email string) error {
	userExists, err := db.Queries.UserExistsByEmail(context.Background(), email)
	if err != nil {
		return err
	}

	if !userExists {
		return errors.New("user not found")
	}

	key := "otp:" + email

	exists, err := redis.Client.Exists(redis.Ctx, key).Result()
	if err != nil {
		return err
	}

	if exists == 1 {
		return errors.New("otp already sent")
	}

	otp := utils.GenerateOTP()
	hashed := utils.HashOTP(otp)

	err = redis.Client.Set(
		redis.Ctx,
		key,
		hashed,
		5*time.Minute,
	).Err()

	if err != nil {
		return err
	}

	println("OTP:", otp)
	return nil
}


func VerifyOTP(email, otp string) (string, error) {
	key := "otp:" + email

	storedHash, err := redis.Client.Get(redis.Ctx, key).Result()
	if err != nil {
		return "", err
	}

	if utils.HashOTP(otp) != storedHash {
		return "", err
	}

	redis.Client.Del(redis.Ctx, key)

	userID := uuid.New().String()

	return utils.CreateJWT(userID, email)
}
