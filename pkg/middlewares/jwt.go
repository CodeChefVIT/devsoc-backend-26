package middlewares

import (
	"os"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

var jwtKey = []byte(os.Getenv("JWT_SECRET"))

func JWTAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		var tokenString string

		cookie, err := c.Cookie("access_token")
		if err == nil && cookie.Value != "" {
			tokenString = cookie.Value
		} else {
			auth := c.Request().Header.Get("Authorization")
			if !strings.HasPrefix(auth, "Bearer ") {
				return echo.ErrUnauthorized
			}
			tokenString = strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		}

		tok, err := jwt.Parse(
			[]byte(tokenString),
			jwt.WithKey(jwa.HS256, jwtKey),
			jwt.WithValidate(true),
		)
		if err != nil {
			return echo.ErrUnauthorized
		}

		tokenType, ok := tok.Get("token_type")
		if !ok || tokenType != "access" {
			return echo.ErrUnauthorized
		}

		// userID := tok.Subject()
		// if userID == "" {
		// 	return echo.ErrUnauthorized
		// }

		emailVal, ok := tok.Get("email")
		if !ok {
			return echo.ErrUnauthorized
		}

		email, ok := emailVal.(string)
		if !ok {
			return echo.ErrUnauthorized
		}
		// c.Set("userID", userID)
		c.Set("email", email)

		return next(c)
	}
}
