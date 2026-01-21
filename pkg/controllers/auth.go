package controllers

import (
	"net/http"
	"time"
	"strings"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/labstack/echo/v4"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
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
		return c.JSON(http.StatusBadRequest, echo.Map{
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
			"message": "Internal server error",
		})
	}
	if err := db.Queries.MarkUserAsVerified(ctx, req.Email); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Internal server error",
		})
	}
	accessToken, refreshToken, err := utils.GenerateTokens(userID.String(),req.Email,)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Failed to generate tokens",
		})
	}

	c.SetCookie(utils.AccessCookie(accessToken))
	c.SetCookie(utils.RefreshCookie(refreshToken))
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
	hashedOTP := utils.HashOTP(otp)
	if err := redis.Client.Set(
		ctx,
		key,
		hashedOTP,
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

func CompleteProfile(c echo.Context) error {
	ctx := c.Request().Context()

	var req models.CompleteProfileRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message:err.Error(),
		})
	}

	req.Name = strings.TrimSpace(req.Name)
	req.RegNo = strings.ToUpper(strings.TrimSpace(req.RegNo))
	req.Gender = strings.ToUpper(strings.TrimSpace(req.Gender))
	req.HostelBlock = strings.ToUpper(strings.TrimSpace(req.HostelBlock))

	if err := utils.Validate.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: utils.FormatValidationErrors(err),
		})
	}

	user, ok := c.Get("user").(sqlc.User)
	if !ok {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: "User context not found",
		})
	}
	if !user.IsVerified {
		return c.JSON(http.StatusUnauthorized, &models.Response{
			Status:  "fail",
			Message: "User not verified",
		})
	}
	if user.IsProfileComplete {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: "Profile already completed",
		})
	}
	existing, err := db.Queries.GetUserByRegNo(ctx, req.RegNo)
	if err == nil && existing.ID != user.ID {
		return c.JSON(http.StatusConflict, &models.Response{
			Status:  "fail",
			Message: "Registration number already in use",
		})
	}
	err = db.Queries.CompleteUserProfile(ctx, sqlc.CompleteUserProfileParams{
		Email:       user.Email,
		Name:        req.Name,
		RegNo:       req.RegNo,
		PhoneNo:     req.PhoneNo,
		Gender:      req.Gender,
		HostelBlock: req.HostelBlock,
		RoomNo:      int32(req.RoomNo),
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: "Failed to complete profile",
		})
	}
	return c.JSON(http.StatusOK, &models.Response{
		Status:  "success",
		Message: "Profile completed successfully",
	})
}
