package middlewares

import (
	"os"
	"strings"

	"net/http"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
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
				return c.JSON(http.StatusUnauthorized, &models.Response{
					Success: false,
					Message: "Missing or invalid Authorization header",
				})
			}
			tokenString = strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		}

		tok, err := jwt.Parse(
			[]byte(tokenString),
			jwt.WithKey(jwa.HS256, jwtKey),
			jwt.WithValidate(true),
		)
		if err != nil {
			return c.JSON(http.StatusUnauthorized, &models.Response{
				Success: false,
				Message: "Invalid token",
			})
		}

		tokenType, ok := tok.Get("token_type")
		if !ok || tokenType != "access" {
			return c.JSON(http.StatusUnauthorized, &models.Response{
				Success: false,
				Message: "Invalid token type",
			})
		}

		userID := tok.Subject()
		if userID == "" {
			return c.JSON(http.StatusUnauthorized, &models.Response{
				Success: false,
				Message: "Missing subject in token",
			})
		}

		emailVal, ok := tok.Get("email")
		if !ok {
			return c.JSON(http.StatusUnauthorized, &models.Response{
				Success: false,
				Message: "Missing email in token",
			})

		}

		email, ok := emailVal.(string)
		if !ok {
			return c.JSON(http.StatusUnauthorized, &models.Response{
				Success: false,
				Message: "Invalid email in token",
			})
		}
		roleVal, ok := tok.Get("role")
		if !ok {
			return c.JSON(http.StatusUnauthorized, &models.Response{
				Success: false,
				Message: "Token missing rol",
			})

		}
		user, err := db.Queries.GetUserByEmail(c.Request().Context(), email)
		if err != nil {
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: "Access denied",
			})
		}

		role, ok := roleVal.(string)
		if userID != user.ID.String() {
			return c.JSON(http.StatusUnauthorized, &models.Response{
				Success: false,
				Message: "Invalid role in token",
			})
		}
		c.Set("userID", userID)
		c.Set("user", user)
		c.Set("email", email)
		c.Set("role", role)
		return next(c)
	}
}
