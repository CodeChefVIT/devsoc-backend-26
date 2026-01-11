package controllers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

var refreshTokenExpiry = 7 * 24 * time.Hour // 7 days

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

// VerifyOTPAndLogin verifies OTP and returns both access and refresh tokens
func VerifyOTPAndLogin(ctx context.Context, email, otp string) (*sqlc.User, string, string, error) {
	key := "otp:" + email

	storedHash, err := redis.Client.Get(redis.Ctx, key).Result()
	if err != nil {
		if redis.IsKeyMissing(err) {
			return nil, "", "", errors.New("otp expired or invalid")
		}
		return nil, "", "", err
	}

	if utils.HashOTP(otp) != storedHash {
		return nil, "", "", errors.New("invalid otp")
	}

	redis.Client.Del(redis.Ctx, key)

	// Get full user info
	user, err := db.Queries.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, "", "", err
	}

	// Create access token
	accessToken, err := utils.CreateAccessToken(&user)
	if err != nil {
		return nil, "", "", errors.New("failed to create access token")
	}

	// Create refresh token
	refreshToken, err := utils.CreateRefreshToken(&user)
	if err != nil {
		return nil, "", "", errors.New("failed to create refresh token")
	}

	// Store refresh token in Redis
	userIDStr := fmt.Sprintf("%x", user.ID.Bytes)
	err = redis.Client.Set(redis.Ctx, "refresh:"+userIDStr, refreshToken, refreshTokenExpiry).Err()
	if err != nil {
		return nil, "", "", errors.New("failed to store refresh token")
	}

	return &user, accessToken, refreshToken, nil
}

// RefreshToken handles token refresh requests
func RefreshToken(c echo.Context) error {
	// Try to get refresh token from cookie first, then header
	var refreshToken string

	cookie, err := c.Cookie("refresh_token")
	if err == nil {
		refreshToken = cookie.Value
	} else {
		// Try from request body
		var req struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := c.Bind(&req); err == nil && req.RefreshToken != "" {
			refreshToken = req.RefreshToken
		}
	}

	if refreshToken == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"status": "failed",
			"error":  "refresh token missing",
		})
	}

	// Parse and validate refresh token
	jwtKey := []byte(utils.Config.JwtSecret)
	tok, err := jwt.Parse([]byte(refreshToken), jwt.WithKey(jwa.HS256, jwtKey))
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"status": "failed",
			"error":  "invalid refresh token",
		})
	}

	// Verify it's a refresh token
	tokenType, ok := tok.Get("token_type")
	if !ok || tokenType != "refresh" {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"status": "failed",
			"error":  "invalid token type",
		})
	}

	// Get user ID from token
	userIDBytes, ok := tok.Get("user_id")
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"status": "failed",
			"error":  "invalid token claims",
		})
	}

	// Convert to string for Redis key and bytes for UUID
	var userIDStr string
	var uuidBytes []byte

	switch v := userIDBytes.(type) {
	case []byte:
		userIDStr = fmt.Sprintf("%x", v)
		uuidBytes = v
	case []interface{}:
		// JWT library parses byte arrays as []interface{}
		uuidBytes = make([]byte, len(v))
		for i, b := range v {
			if num, ok := b.(float64); ok {
				uuidBytes[i] = byte(num)
			}
		}
		userIDStr = fmt.Sprintf("%x", uuidBytes)
	case string:
		userIDStr = v
	default:
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"status": "failed",
			"error":  "invalid user id format",
		})
	}

	// Verify refresh token matches stored one
	storedToken, err := redis.Client.Get(redis.Ctx, "refresh:"+userIDStr).Result()
	if err != nil {
		if redis.IsKeyMissing(err) {
			return c.JSON(http.StatusUnauthorized, map[string]string{
				"status": "failed",
				"error":  "refresh token expired",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"status": "failed",
			"error":  "internal error",
		})
	}

	if storedToken != refreshToken {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"status": "failed",
			"error":  "refresh token mismatch",
		})
	}

	// Parse UUID for database query
	var parsedUUID uuid.UUID
	var err2 error

	if uuidBytes != nil && len(uuidBytes) == 16 {
		parsedUUID, err2 = uuid.FromBytes(uuidBytes)
	} else {
		parsedUUID, err2 = uuid.Parse(userIDStr)
	}

	if err2 != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"status": "failed",
			"error":  "invalid user id",
		})
	}

	var pgUUID pgtype.UUID
	pgUUID.Bytes = parsedUUID
	pgUUID.Valid = true

	// Get user from database
	user, err := db.Queries.GetUserById(c.Request().Context(), pgUUID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"status": "failed",
			"error":  "user not found",
		})
	}

	// Generate new tokens
	newAccessToken, err := utils.CreateAccessToken(&user)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"status": "failed",
			"error":  "failed to generate access token",
		})
	}

	newRefreshToken, err := utils.CreateRefreshToken(&user)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"status": "failed",
			"error":  "failed to generate refresh token",
		})
	}

	// Store new refresh token in Redis
	err = redis.Client.Set(redis.Ctx, "refresh:"+userIDStr, newRefreshToken, refreshTokenExpiry).Err()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"status": "failed",
			"error":  "failed to store refresh token",
		})
	}

	// Set cookies
	c.SetCookie(&http.Cookie{
		Name:     "access_token",
		Value:    newAccessToken,
		MaxAge:   3600, // 1 ghanta
		HttpOnly: true,
		Secure:   true,
		Path:     "/",
		SameSite: http.SameSiteNoneMode,
	})

	c.SetCookie(&http.Cookie{
		Name:     "refresh_token",
		Value:    newRefreshToken,
		MaxAge:   7200, // 2 ghante
		HttpOnly: true,
		Secure:   true,
		Path:     "/",
		SameSite: http.SameSiteNoneMode,
	})

	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":        "success",
		"message":       "tokens refreshed",
		"access_token":  newAccessToken,
		"refresh_token": newRefreshToken,
	})
}

// Logout invalidates the refresh token
func Logout(c echo.Context) error {
	userID := c.Get("userID").(string)

	// Delete refresh token from Redis
	redis.Client.Del(redis.Ctx, "refresh:"+userID)

	// Clear cookies
	c.SetCookie(&http.Cookie{
		Name:     "access_token",
		Value:    "",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		Path:     "/",
	})

	c.SetCookie(&http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		Path:     "/",
	})

	return c.JSON(http.StatusOK, map[string]string{
		"status":  "success",
		"message": "logged out successfully",
	})
}

// Legacy VerifyOTP for backward compatibility
func VerifyOTP(email, otp string) (string, error) {
	key := "otp:" + email

	storedHash, err := redis.Client.Get(redis.Ctx, key).Result()
	if err != nil {
		if redis.IsKeyMissing(err) {
			return "", errors.New("otp expired or invalid")
		}
		return "", err
	}

	if utils.HashOTP(otp) != storedHash {
		return "", errors.New("invalid otp")
	}

	redis.Client.Del(redis.Ctx, key)

	userID, err := db.Queries.GetUserIDByEmail(context.Background(), email)
	if err != nil {
		return "", err
	}

	return utils.CreateJWT(userID.String(), email)
}
