package controllers

import (
	"net/http"
	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/labstack/echo/v4"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

func VerifyOTP(c echo.Context) error {
	var req dto.VerifyOTP

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"status": "failed",
			"error":  "invalid request",
		})
	}

	if err := validator.ValidatePayload(req); err != nil {
		return c.JSON(http.StatusNotAcceptable, echo.Map{
			"status": "failed",
			"error":  "invalid input",
		})
	}

	ctx := c.Request().Context()
	key := "otp:" + req.Email

	stored, err := redis.Client.Get(ctx, key).Result()
	if err != nil || utils.HashOTP(req.OTP) != stored {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"status": "failed",
			"error":  "invalid otp",
		})
	}

	redis.Client.Del(ctx, key)

	user, err := db.Queries.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"status": "failed",
			"error":  "user not found",
		})
	}

	accessToken, err := auth.CreateAccessToken(&user)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"status": "failed",
			"error":  "token generation failed",
		})
	}

	refreshToken, err := auth.CreateRefreshToken(&user)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"status": "failed",
			"error":  "token generation failed",
		})
	}

	redis.Client.Set(
		ctx,
		"refresh:"+user.ID.String(),
		refreshToken,
		24*time.Hour,
	)

	c.SetCookie(utils.AccessCookie(accessToken))
	c.SetCookie(utils.RefreshCookie(refreshToken))

	return c.JSON(http.StatusOK, echo.Map{
		"status":  "success",
		"message": "login successful",
		"data": echo.Map{
			"user_id": user.ID,
			"email":   user.Email,
		},
	})
}


func RequestOTP(c echo.Context) error {
	var req dto.RequestOTP

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"status": "failed",
			"error":  "invalid request",
		})
	}

	if err := validator.ValidatePayload(req); err != nil {
		return c.JSON(http.StatusNotAcceptable, echo.Map{
			"status": "failed",
			"error":  "invalid input",
		})
	}

	ctx := c.Request().Context()

	_, err := db.Queries.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"status": "failed",
			"error":  "user not found",
		})
	}

	key := "otp:" + req.Email

	exists, _ := redis.Client.Exists(ctx, key).Result()
	if exists == 1 {
		return c.JSON(http.StatusTooManyRequests, echo.Map{
			"status": "failed",
			"error":  "otp already sent",
		})
	}

	otp, _ := utils.GenerateOTP()
	hashed := utils.HashOTP(otp)

	err = redis.Client.Set(ctx, key, hashed, 5*time.Minute).Err()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"status": "failed",
			"error":  "failed to store otp",
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":  "success",
		"message": "otp generated",
	})
}


func Logout(c echo.Context) error {
	accessErr := utils.ClearCookie(c, "access_token")
	refreshErr := utils.ClearCookie(c, "refresh_token")

	if accessErr != nil || refreshErr != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Logout failed cookies not found",
		})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"message": "bye bye!",
	})
}
func RefreshToken(c echo.Context) error {
	rtCookie, err := c.Cookie("refresh_token")
	if err != nil || rtCookie.Value == "" {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"message": "Refresh token missing",
		})
	}
	refreshToken := rtCookie.Value
	token, err := jwt.ParseString(refreshToken, jwt.WithKey(jwa.HS256, utils.JwtKey))
	if err != nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"message": "Invalid refresh token",
		})
	}
	userID := token.Subject()
	emailClaim, ok := token.Get("email")
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"message": "Invalid token claims",
		})
	}
	email, ok := emailClaim.(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"message": "Invalid email claim",
		})
	}
	newAccessToken, newRefreshToken, err := utils.GenerateTokens(userID, email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Failed to generate tokens",
		})
	}
	c.SetCookie(utils.AccessCookie(newAccessToken))
	c.SetCookie(utils.RefreshCookie(newRefreshToken))

	return c.JSON(http.StatusOK, echo.Map{
		"message": "Tokens refreshed successfully",
	})
}

