package controllers

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/worker"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
)
// fix before contest 
func Signup(c echo.Context) error {
	return c.JSON(http.StatusNotImplemented, echo.Map{"status": "failed", "error": "signup disabled; use OAuth"})
}

func Login(c echo.Context) error {
	return c.JSON(http.StatusNotImplemented, echo.Map{"status": "failed", "error": "login disabled; use OAuth"})
}

func Logout(c echo.Context) error {
	accessErr := utils.ClearCookie(c, "access_token")
	refreshErr := utils.ClearCookie(c, "refresh_token")

	if accessErr != nil || refreshErr != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Logout failed cookies not found",
		})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"message": "bye bye!",
	})
}

func RefreshToken(c echo.Context) error {
	ctx := c.Request().Context()
	rtCookie, err := c.Cookie("refresh_token")
	if err != nil || rtCookie.Value == "" {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"message": "Refresh token missing",
		})
	}

	refreshToken := rtCookie.Value

	token, err := jwt.ParseString(refreshToken, jwt.WithKey(jwa.HS256, utils.JwtKey))
	if err != nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"message": "Invalid refresh token",
		})
	}

	userID := token.Subject()

	emailClaim, ok := token.Get("email")
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"message": "Invalid token claims",
		})
	}

	email, ok := emailClaim.(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"message": "Invalid email claim",
		})
	}
	user, err := db.Queries.GetUserByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"status": "failed",
			"error":  "user not found",
		})
	}

	newAccessToken, newRefreshToken, err := utils.GenerateTokens(userID,user.Role, email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Failed to generate tokens",
		})
	}

	c.SetCookie(utils.AccessCookie(newAccessToken))
	c.SetCookie(utils.RefreshCookie(newRefreshToken))

	return c.JSON(http.StatusOK, echo.Map{
		"message": "Tokens refreshed successfully",
	})
}

// AuthMe returns the current access token and user info when an access_cookie
// is present and valid. This helps frontend sync session after OAuth redirects.
func AuthMe(c echo.Context) error {
	// Try to read access token cookie
	atCookie, err := c.Cookie("access_token")
	if err != nil || atCookie.Value == "" {
		return c.JSON(http.StatusUnauthorized, echo.Map{"message": "no access token"})
	}

	tokenStr := atCookie.Value
	tok, err := jwt.ParseString(tokenStr, jwt.WithKey(jwa.HS256, utils.JwtKey))
	if err != nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{"message": "invalid token"})
	}

	// ensure token_type == access
	tokenType, ok := tok.Get("token_type")
	if !ok || tokenType != "access" {
		return c.JSON(http.StatusUnauthorized, echo.Map{"message": "invalid token type"})
	}

	// get email and subject
	emailClaim, ok := tok.Get("email")
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{"message": "invalid token claims"})
	}
	email, _ := emailClaim.(string)

	userID := tok.Subject()

	return c.JSON(http.StatusOK, echo.Map{
		"user_id": userID,
		"email":   email,
	})
}

func BulkSignup(c echo.Context) error {
	file, err := c.FormFile("file")
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "CSV required")
	}

	src, _ := file.Open()
	defer src.Close()

	reader := csv.NewReader(src)
	rows, err := reader.ReadAll()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid CSV format")
	}

	rows = rows[1:]

	ctx := c.Request().Context()
	jobs := make(chan dto.SignupJob, len(rows))
	results := make(chan dto.SignupResult, len(rows))

	workerCount := 8
	for i := 0; i < workerCount; i++ {
		go worker.SignupWorker(ctx, jobs, results)
	}

	for _, row := range rows {
		jobs <- dto.SignupJob{Email: row[0]}
	}
	close(jobs)
	var output [][]string
	output = append(output, []string{"email", "password", "status", "error"})
	for i := 0; i < len(rows); i++ {
		res := <-results
		output = append(output, []string{
			res.Email,
			res.Password,
			res.Status,
			res.Error,
		})
	}
	return utils.WriteCSVResponse(c, output)
}

