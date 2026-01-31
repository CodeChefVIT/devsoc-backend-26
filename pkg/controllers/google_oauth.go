package controllers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

// GoogleTokenInfo represents the response from Google's tokeninfo endpoint
type GoogleTokenInfo struct {
	Iss           string `json:"iss"`
	Azp           string `json:"azp"`
	Aud           string `json:"aud"`
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Exp           string `json:"exp"`
	Hd            string `json:"hd"`
}

// GoogleOAuth accepts an ID token from the client, verifies it with Google,
// then creates or fetches a user and issues backend JWT cookies.
func GoogleOAuth(c echo.Context) error {
	var req struct {
		IDToken string `json:"id_token"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"status": "failed", "error": "invalid request"})
	}
	if req.IDToken == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"status": "failed", "error": "id_token required"})
	}

	// Verify token with Google tokeninfo endpoint
	tokeninfoURL := "https://oauth2.googleapis.com/tokeninfo?id_token=" + url.QueryEscape(req.IDToken)
	resp, err := http.Get(tokeninfoURL)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "token verification failed"})
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return c.JSON(http.StatusUnauthorized, echo.Map{"status": "failed", "error": fmt.Sprintf("invalid token: %s", string(body))})
	}
	var info GoogleTokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to parse tokeninfo"})
	}

	// Validate audience if configured
	if utils.Config.GoogleClientID != "" && info.Aud != utils.Config.GoogleClientID {
		return c.JSON(http.StatusUnauthorized, echo.Map{"status": "failed", "error": "invalid token audience"})
	}

	if info.Email == "" {
		return c.JSON(http.StatusUnauthorized, echo.Map{"status": "failed", "error": "email not present in token"})
	}
	if info.EmailVerified != "true" && info.EmailVerified != "1" {
		return c.JSON(http.StatusUnauthorized, echo.Map{"status": "failed", "error": "email not verified by provider"})
	}

	ctx := c.Request().Context()
	// Try to get user
	user, err := db.Queries.GetUserByEmail(ctx, info.Email)
	if err != nil {
		// create new user
		userID := uuid.New()
		err = db.Queries.CreateUser(ctx, sqlc.CreateUserParams{
			ID:       pgtype.UUID{Bytes: userID, Valid: true},
			Email:    info.Email,
			PassHash: "",
		})
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to create user"})
		}
		if err := db.Queries.MarkUserAsVerified(ctx, info.Email); err != nil {
			// non-fatal
		}
		user, err = db.Queries.GetUserByEmail(ctx, info.Email)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to fetch created user"})
		}
	}

	if !user.ID.Valid {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "invalid user id"})
	}

	userID := uuid.UUID(user.ID.Bytes).String()
	accessToken, refreshToken, err := utils.GenerateTokens(userID, user.Role, user.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "token generation failed"})
	}

	// store refresh token
	err = redis.Client.Set(ctx, "auth:refresh:"+userID, refreshToken, 24*time.Hour).Err()
	if err != nil {
		// log but continue
	}

	c.SetCookie(utils.AccessCookie(accessToken))
	c.SetCookie(utils.RefreshCookie(refreshToken))

	return c.JSON(http.StatusOK, echo.Map{
		"status":  "success",
		"message": "login successful",
		"data": echo.Map{
			"user_id":      userID,
			"email":        user.Email,
			"accessToken":  accessToken,
			"refreshToken": refreshToken,
		},
	})
}

// GoogleAuthStart redirects the user to Google's OAuth consent page
func GoogleAuthStart(c echo.Context) error {
	clientID := utils.Config.GoogleClientID
	if clientID == "" {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "google client id not configured"})
	}
	// Use backend callback URL based on request host. Use https when
	// cookies are marked secure (e.g., running behind TLS).
	scheme := "http"
	if utils.Config.CookieSecure {
		scheme = "https"
	}
	redirectURI := fmt.Sprintf("%s://%s/auth/google/callback", scheme, c.Request().Host)
	authURL := fmt.Sprintf(
		"https://accounts.google.com/o/oauth2/v2/auth?client_id=%s&redirect_uri=%s&response_type=code&scope=openid+email+profile&access_type=offline&prompt=consent",
		url.QueryEscape(clientID), url.QueryEscape(redirectURI),
	)

	return c.Redirect(http.StatusFound, authURL)
}

// GoogleAuthCallback handles Google's OAuth callback (code exchange)
func GoogleAuthCallback(c echo.Context) error {
	code := c.QueryParam("code")
	if code == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"status": "failed", "error": "code missing"})
	}

	// Exchange code for tokens
	tokenEndpoint := "https://oauth2.googleapis.com/token"
	data := url.Values{}
	data.Set("code", code)
	data.Set("client_id", utils.Config.GoogleClientID)
	data.Set("client_secret", utils.Config.GoogleClientSecret)
	// redirect_uri must match the one used in auth request; use backend callback URL
	scheme := "http"
	if utils.Config.CookieSecure {
		scheme = "https"
	}
	callbackURL := fmt.Sprintf("%s://%s/auth/google/callback", scheme, c.Request().Host)
	data.Set("redirect_uri", callbackURL)
	data.Set("grant_type", "authorization_code")

	resp, err := http.PostForm(tokenEndpoint, data)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "token exchange failed"})
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return c.JSON(http.StatusUnauthorized, echo.Map{"status": "failed", "error": fmt.Sprintf("token exchange failed: %s", string(body))})
	}

	var tok struct {
		AccessToken string `json:"access_token"`
		IdToken     string `json:"id_token"`
		ExpiresIn   int    `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to parse token response"})
	}

	// Verify id_token via tokeninfo
	tokeninfoURL := "https://oauth2.googleapis.com/tokeninfo?id_token=" + url.QueryEscape(tok.IdToken)
	tiResp, err := http.Get(tokeninfoURL)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "tokeninfo failed"})
	}
	defer tiResp.Body.Close()
	if tiResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(tiResp.Body)
		return c.JSON(http.StatusUnauthorized, echo.Map{"status": "failed", "error": fmt.Sprintf("invalid id_token: %s", string(body))})
	}
	var info GoogleTokenInfo
	if err := json.NewDecoder(tiResp.Body).Decode(&info); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to decode tokeninfo"})
	}

	// Now reuse logic to create/get user and issue backend tokens
	ctx := c.Request().Context()
	user, err := db.Queries.GetUserByEmail(ctx, info.Email)
	if err != nil {
		// create new user
		userID := uuid.New()
		err = db.Queries.CreateUser(ctx, sqlc.CreateUserParams{
			ID:       pgtype.UUID{Bytes: userID, Valid: true},
			Email:    info.Email,
			PassHash: "",
		})
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to create user"})
		}
		if err := db.Queries.MarkUserAsVerified(ctx, info.Email); err != nil {
			// non-fatal
		}
		user, err = db.Queries.GetUserByEmail(ctx, info.Email)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to fetch created user"})
		}
	}

	if !user.ID.Valid {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "invalid user id"})
	}

	userID := uuid.UUID(user.ID.Bytes).String()
	accessToken, refreshToken, err := utils.GenerateTokens(userID, user.Role, user.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "token generation failed"})
	}

	// store refresh token
	_ = redis.Client.Set(ctx, "auth:refresh:"+userID, refreshToken, 24*time.Hour).Err()

	c.SetCookie(utils.AccessCookie(accessToken))
	c.SetCookie(utils.RefreshCookie(refreshToken))

	// Redirect back to frontend
	frontend := strings.TrimRight(utils.Config.FrontendURL, "/")
	return c.Redirect(http.StatusFound, frontend)
}
