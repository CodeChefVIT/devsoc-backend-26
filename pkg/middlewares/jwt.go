package middlewares

import (
	//@atharva, i added otp printing for debugging, hata dena baad mein
	"os"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"fmt"
)

var jwtKey = []byte(os.Getenv("JWT_SECRET"))

func JWTAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		var tokenString string

		// Try to get token from cookie first
		cookie, err := c.Cookie("access_token")
		if err == nil && cookie.Value != "" {
			tokenString = cookie.Value
		} else {
			// Fallback to Authorization header
			auth := c.Request().Header.Get("Authorization")
			if strings.HasPrefix(auth, "Bearer ") {
				tokenString = strings.TrimPrefix(auth, "Bearer ")
			}
		}

		if tokenString == "" {
			return echo.ErrUnauthorized
		}

		tok, err := jwt.Parse(
			[]byte(tokenString),
			jwt.WithKey(jwa.HS256, jwtKey),
		)
		if err != nil {
			return echo.ErrUnauthorized
		}

		// Verify it's an access token (not refresh)
		tokenType, ok := tok.Get("token_type")
		if ok && tokenType == "refresh" {
			return echo.ErrUnauthorized
		}

		// Get user ID - handle both old format (string) and new format (bytes)
		var userIDStr string
		userIDVal, ok := tok.Get("user_id")
		if ok {
			switch v := userIDVal.(type) {
			case []byte:
				userIDStr = fmt.Sprintf("%x", v)
			case string:
				userIDStr = v
			}
		} else {
			// Fallback to subject for old tokens
			userIDStr = tok.Subject()
		}

		if userIDStr == "" {
			return echo.ErrUnauthorized
		}
		c.Set("userID", userIDStr)

		emailVal, ok := tok.Get("email")
		if !ok {
			return echo.ErrUnauthorized
		}
		email, ok := emailVal.(string)
		if !ok {
			return echo.ErrUnauthorized
		}
		c.Set("email", email)

		// Get role if present
		roleVal, ok := tok.Get("role")
		if ok {
			if role, ok := roleVal.(string); ok {
				c.Set("role", role)
			}
		}

		return next(c)
	}
}
