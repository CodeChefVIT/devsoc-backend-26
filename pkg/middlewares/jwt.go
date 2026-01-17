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
		var tokenString string

		// Reading from access_token pookie (from handlers)
		cookie, err := c.Cookie("access_token")
		if err == nil && cookie.Value != "" {
			tokenString = cookie.Value
		} else {
			// if that is not working, we use AuthZ: Bearer header
			auth := c.Request().Header.Get("Authorization")
			if !strings.HasPrefix(auth, "Bearer ") {
				return echo.ErrUnauthorized
			}
			tokenString = strings.TrimPrefix(auth, "Bearer ")
		}
		//fmt.Println(auth)

		//parse and validate JWT		
		tok, err := jwt.Parse(
			[]byte(tokenString),
			jwt.WithKey(jwa.HS256, jwtKey),
		)
		//fmt.Println("Parsed Token:", tok)
		if err != nil {
			return echo.ErrUnauthorized
		}
		// verifying token_type is "access"
		tokenType, ok := tok.Get("token_type")
		if !ok || tokenType != "access" {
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

