package controllers

import (
	"context"
	"errors"
	"time"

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

	otp, err := utils.GenerateOTP()
	if err != nil {
		return errors.New("failed to generate otp")
	}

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

	err = utils.SendMail(email, otp)
	if err != nil {
		redis.Client.Del(redis.Ctx, key)
		return err
	}

	return nil
}

func VerifyOTP(email, otp string) (accessToken string, refreshToken string, err error) {
	key := "otp:" + email

	storedHash, err := redis.Client.Get(redis.Ctx, key).Result()
	if err != nil {
		if redis.IsKeyMissing(err) {
			return "", "",errors.New("otp expired or invalid")
		}
		return "", "",err
	}

	if utils.HashOTP(otp) != storedHash {
		return "", "", errors.New("invalid otp")
	}

	redis.Client.Del(redis.Ctx, key)

	userID, err := db.Queries.GetUserIDByEmail(context.Background(), email)
	if err != nil {
		return "", "",err
	}

	// dB fnc - Marks user as verified in dB
	err = db.Queries.MarkUserAsVerified(context.Background(), email)
	if err != nil {
		return "", "", err
	}

	// Access Token generation (1 hR)
	accessToken, err = utils.CreateJWT(userID.String(), email, "access", 1*time.Hour)
	if err != nil {
		return "", "", err
	}

	// Refresh Token generation (2 hR)
	refreshToken, err = utils.CreateJWT(userID.String(), email, "refresh", 2*time.Hour)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}
