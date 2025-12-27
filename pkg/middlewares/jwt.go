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
		auth := c.Request().Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			return echo.ErrUnauthorized
		}

		tokenString := strings.TrimPrefix(auth, "Bearer ")

		tok, err := jwt.Parse(
			[]byte(tokenString),
			jwt.WithKey(jwa.HS256, jwtKey),
		)
		if err != nil {
			return echo.ErrUnauthorized
		}

		uid, ok := tok.Get("user_id")
		if !ok {
			return echo.ErrUnauthorized
		}

		userID, ok := uid.(string)
		if !ok {
			return echo.ErrUnauthorized
		}

		c.Set("user_id", userID)

		return next(c)
	}
}