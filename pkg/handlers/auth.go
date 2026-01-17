package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"os"
)

func RequestOTP(c echo.Context) error {
	var req struct {
		Email string `json:"email"`
	}

	if err := c.Bind(&req); err != nil || req.Email == "" {
		return c.JSON(http.StatusBadRequest, "invalid email")
	}

	err := controllers.SendOTP(req.Email)
	if err != nil {
		switch err.Error() {
		case "user not found":
			return c.JSON(http.StatusNotFound, "user does not exist")
		case "otp already sent":
			return c.JSON(http.StatusOK, "OTP already sent. Please check your email.")
		default:
			return c.JSON(http.StatusInternalServerError, "failed to send otp")
		}
	}

	return c.JSON(http.StatusOK, "OTP sent")
}

func VerifyOTP(c echo.Context) error {
	var req struct {
		Email string `json:"email"`
		OTP   string `json:"otp"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, "invalid request")
	}

	accessToken, refreshToken, err := controllers.VerifyOTP(req.Email, req.OTP)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, "invalid or expired otp")
	}

	// access token in pookie
	c.SetCookie(&http.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		Path:     "/",
		MaxAge:   3600, // 1 ghanta
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	// refresh token in pookie
	c.SetCookie(&http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		MaxAge:   7200, // 2 ghante
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	return c.JSON(http.StatusOK, map[string]string{
		"message": "user verified and logged in",
	})
}

func Refresh(c echo.Context) error {
	// Reading refresh token from pookie
	cookie, err := c.Cookie("refresh_token")
	if err != nil || cookie.Value == "" {
		return c.JSON(http.StatusUnauthorized, "missing refresh token")
	}

	jwtKey := []byte(os.Getenv("JWT_SECRET"))

	// Parsing and validatng refresh token
	tok, err := jwt.Parse(
		[]byte(cookie.Value),
		jwt.WithKey(jwa.HS256, jwtKey),
	)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, "invalid or expired refresh token")
	}

	// Verify token_type is "refresh"
	tokenType, ok := tok.Get("token_type")
	if !ok || tokenType != "refresh" {
		return c.JSON(http.StatusUnauthorized, "invalid token type")
	}

	// Extracting ujer info
	userID := tok.Subject()
	emailVal, ok := tok.Get("email")
	if !ok {
		return c.JSON(http.StatusUnauthorized, "invalid token claims")
	}

	email, ok := emailVal.(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, "invalid email claim")
	}

	// Issuing new access token (1 hour)
	newAccessToken, err := utils.CreateJWT(userID, email, "access", 1*time.Hour)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, "failed to create token")
	}

	// Setting that new access token pookie
	c.SetCookie(&http.Cookie{
		Name:     "access_token",
		Value:    newAccessToken,
		Path:     "/",
		MaxAge:   3600, // 1 hour
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	return c.JSON(http.StatusOK, map[string]string{
		"message": "accesstoken refreshed",
	})
}