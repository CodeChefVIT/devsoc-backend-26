package controllers

import (
	
	"net/http"
	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/labstack/echo/v4"
)



func VerifyOTP(c echo.Context) error {
	ctx := c.Request().Context()

	var req dto.Verify
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Invalid request payload",
		})
	}

	otpKey := "otp:" + req.Email
	attemptKey := "otp_attempts:" + req.Email

	attempts, _ := redis.Client.Incr(ctx, attemptKey).Result()
	if attempts == 1 {
		redis.Client.Expire(ctx, attemptKey, 10*time.Minute)
	}
	if attempts > 5 {
		return c.JSON(http.StatusTooManyRequests, echo.Map{
			"message": "Too many invalid attempts. Try again later.",
		})
	}

	storedHash, err := redis.Client.Get(ctx, otpKey).Result()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "OTP not sent or expired",
		})
	}

	if utils.HashOTP(req.OTP) != storedHash {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Invalid OTP",
		})
	}
	redis.Client.Del(ctx, otpKey, attemptKey)
	userID, err := db.Queries.GetUserIDByEmail(ctx, req.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Internal server error2",
		})
	}
	if err := db.Queries.MarkUserAsVerified(ctx, req.Email); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Internal server error3",
		})
	}
	accessToken, err := utils.CreateJWT(userID.String(), req.Email, "access", time.Hour)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Internal server error4",
		})
	}
	refreshToken, err := utils.CreateJWT(userID.String(), req.Email, "refresh", 24*time.Hour)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Internal server error5",
		})
	}
	c.SetCookie(&http.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   int(time.Hour.Seconds()),
	})
	c.SetCookie(&http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   int((24 * time.Hour).Seconds()),
	})

	return c.JSON(http.StatusOK, echo.Map{
		"message": "Login successful",
	})
}

func RequestOTP(c echo.Context) error {
	ctx := c.Request().Context()
	var req dto.RequestOTP

	if err := c.Bind(&req); err != nil || req.Email == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Invalid email",
		})
	}
	userExists, err := db.Queries.UserExistsByEmail(ctx, req.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Internal server error",
		})
	}
	if !userExists {
		return c.JSON(http.StatusNotFound, echo.Map{
			"message": "User not found",
		})
	}
	key := "otp:" + req.Email
	exists, err := redis.Client.Exists(ctx, key).Result()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Internal server error",
		})
	}
	if exists == 1 {
		return c.JSON(http.StatusTooManyRequests, echo.Map{
			"message": "OTP already sent. Please wait before requesting again.",
		})
	}
	otp, err := utils.GenerateOTP()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Failed to generate OTP",
		})
	}
	hashed := utils.HashOTP(otp)
	if err := redis.Client.Set(
		ctx,
		key,
		hashed,
		5*time.Minute,
	).Err(); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Internal server error",
		})
	}
	if err := utils.SendMail(req.Email, otp); err != nil {
		redis.Client.Del(ctx, key)
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Failed to send OTP",
		})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"message": "OTP sent successfully",
	})
}


func SendOTP(email string) error {
	

	return nil
}
