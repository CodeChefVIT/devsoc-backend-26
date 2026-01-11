package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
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

	// adedd both ref n access tokens
	user, accessToken, refreshToken, err := controllers.VerifyOTPAndLogin(c.Request().Context(), req.Email, req.OTP)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, "invalid or expired otp")
	}

	// Set HTTP-only cookies
	c.SetCookie(&http.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		MaxAge:   3600, // 1 ghanta
		HttpOnly: true,
		Secure:   true,
		Path:     "/",
		SameSite: http.SameSiteNoneMode,
	})

	c.SetCookie(&http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		MaxAge:   7200, // 2 ghante
		HttpOnly: true,
		Secure:   true,
		Path:     "/",
		SameSite: http.SameSiteNoneMode,
	})

	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":        "success",
		"message":       "login successful",
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"user": map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
			"role":  user.Role,
		},
	})
}
