package middlewares

import (
	"os"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
	//"fmt"
)

var jwtKey = []byte(os.Getenv("JWT_SECRET"))

func JWTAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		auth := c.Request().Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			return echo.ErrUnauthorized
		}
		//fmt.Println(auth)

		tokenString := strings.TrimPrefix(auth, "Bearer ")
		tokenString := strings.TrimPrefix(auth, "Bearer ")

		tok, err := jwt.Parse(
			[]byte(tokenString),
		tok, err := jwt.Parse(
			[]byte(tokenString),
			jwt.WithKey(jwa.HS256, jwtKey),
		)
		//fmt.Println("Parsed Token:", tok)
		if err != nil {
			return echo.ErrUnauthorized
		}
		userID := tok.Subject()
		if userID == "" {
			return echo.ErrUnauthorized
		}
		c.Set("userID", userID)
		emailVal, ok := tok.Get("email")
		if !ok {
			return echo.ErrUnauthorized
		}
		email, ok := emailVal.(string)
		if !ok {
			return echo.ErrUnauthorized
		}
		c.Set("email", email)
		//fmt.Println("Authenticated UserID:", userID, "Email:", email)

		return next(c)
	}
}

