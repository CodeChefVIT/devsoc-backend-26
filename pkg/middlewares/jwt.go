package middlewares

import (
	"os"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"net/http"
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

		userID := tok.Subject()
		if userID == "" {
			return echo.ErrUnauthorized
		}
 


		emailVal, ok := tok.Get("email")
		if !ok {
			return echo.ErrUnauthorized
		}

		email, ok := emailVal.(string)
		if !ok {
			return echo.ErrUnauthorized
		}
		roleVal, ok := tok.Get("role")
		if !ok {
			return echo.ErrUnauthorized
		}
		user, err := db.Queries.GetUserByEmail(c.Request().Context(), email)
	    if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"status": "failed",
			"error":  "Access Denied",
		})

	}

		role, ok := roleVal.(string)
		if userID != user.ID.String(){
			return c.JSON(http.StatusNotFound, echo.Map{
			"status": "failed",
			"error":  "Not a valid token",
		})
		}
		c.Set("userID", userID)
		c.Set("user", user)
		c.Set("email", email)
		c.Set("role",role)
		return next(c)
	}
}
