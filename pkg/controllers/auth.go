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
	var req dto.Signup

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"status": "failed",
			"error":  "invalid request",
		})
	}

	if err := utils.ValidatePayload(req); err != nil {
		return c.JSON(http.StatusNotAcceptable, echo.Map{
			"status": "failed",
			"error":  "invalid input",
		})
	}

	ctx := c.Request().Context()

	exists, err := db.Queries.UserExistsByEmail(ctx, req.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"status": "failed",
			"error":  "failed to check user",
		})
	}

	if exists {
		return c.JSON(http.StatusConflict, echo.Map{
			"status": "failed",
			"error":  "user already exists",
		})
	}

	secret, _ := utils.GeneratePass()
	hashedSecret := utils.HashPass(secret)

	userID := uuid.New()

	err = db.Queries.CreateUser(ctx, sqlc.CreateUserParams{
		ID:       pgtype.UUID{Bytes: userID, Valid: true},
		Email:    req.Email,
		PassHash: hashedSecret,
	})
	if err != nil {
		fmt.Printf("%v\n", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"status": "failed",
			"error":  "failed to create user",
		})
	}

	if err := db.Queries.MarkUserAsVerified(ctx, req.Email); err != nil {
		fmt.Printf("%v\n", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"status": "failed",
			"error":  "failed to verify user",
		})
	}

	key := "auth:secret:" + req.Email

	err = redis.Client.Set(
		ctx,
		key,
		hashedSecret,
		7*24*time.Hour,
	).Err()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"status": "failed",
			"error":  "failed to store credentials",
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status": "success",
		"data": echo.Map{
			"login_secret": secret,
			"expires_in":   "7 days",
		},
	})
}

func Login(c echo.Context) error {
	var req dto.Login

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"status": "failed",
			"error":  "invalid request",
		})
	}

	if err := utils.ValidatePayload(req); err != nil {
		return c.JSON(http.StatusNotAcceptable, echo.Map{
			"status": "failed",
			"error":  "invalid input",
		})
	}

	ctx := c.Request().Context()
	key := "auth:secret:" + req.Email

	stored, err := redis.Client.Get(ctx, key).Result()
	if err != nil || utils.HashPass(req.Secret) != stored {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"status": "failed",
			"error":  "invalid credentials",
		})
	}

	user, err := db.Queries.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"status": "failed",
			"error":  "user not found",
		})
	}

	if !user.ID.Valid {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"status": "failed",
			"error":  "invalid user id",
		})
	}

	userID := uuid.UUID(user.ID.Bytes).String()
	accessToken, refreshToken, err := utils.GenerateTokens(userID,user.Role, user.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"status":  "failed",
			"message": err.Error(),
			"error":   "token generation failed",
		})
	}

	redis.Client.Set(
		ctx,
		"auth:refresh:"+userID,
		refreshToken,
		24*time.Hour,
	)

	c.SetCookie(utils.AccessCookie(accessToken))
	c.SetCookie(utils.RefreshCookie(refreshToken))

	return c.JSON(http.StatusOK, echo.Map{
		"status":  "success",
		"message": "login successful",
		"data": echo.Map{
			"user_id": userID,
			"email":   user.Email,
		},
	})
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

