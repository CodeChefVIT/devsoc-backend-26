package controllers

import (
	"encoding/base64"
	"encoding/json"
	"errors"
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

type GoogleUserInfo struct {
	Sub     string `json:"sub"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Picture string `json:"picture"`
}

// GoogleOAuth accepts an ID token from the client, verifies it with Google,
// then creates or fetches a user and issues backend JWT cookies.
func GoogleOAuth(c echo.Context) error {
	var req struct {
		IDToken     string `json:"id_token"`
		AccessToken string `json:"access_token"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"status": "failed", "error": "invalid request"})
	}
	if req.IDToken != "" {
		fmt.Println("ID TOKEN provided")
	} else if req.AccessToken != "" {
		fmt.Println("Access token provided")
	} else {
		return c.JSON(http.StatusBadRequest, echo.Map{"status": "failed", "error": "id_token or access_token required"})
	}

	var info GoogleTokenInfo
	var userInfo GoogleUserInfo

	if req.IDToken != "" {
		// Verify id_token with Google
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

		if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to parse tokeninfo"})
		}

		if !isEmailOrHdAllowed(info.Email, info.Hd) {
			return c.JSON(http.StatusUnauthorized, echo.Map{"status": "failed", "error": "email domain not allowed"})
		}
	} else {
		// Validate access token by calling userinfo endpoint
		userinfoURL := "https://openidconnect.googleapis.com/v1/userinfo"
		ctx := c.Request().Context()
		reqU, _ := http.NewRequestWithContext(ctx, "GET", userinfoURL, nil)
		reqU.Header.Set("Authorization", "Bearer "+req.AccessToken)
		uresp, uerr := http.DefaultClient.Do(reqU)
		if uerr != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to validate access token"})
		}
		defer uresp.Body.Close()
		if uresp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(uresp.Body)
			return c.JSON(http.StatusUnauthorized, echo.Map{"status": "failed", "error": fmt.Sprintf("invalid access token: %s", string(body))})
		}
		if err := json.NewDecoder(uresp.Body).Decode(&userInfo); err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to parse userinfo"})
		}
		// populate info fields we need from userInfo
		info.Email = userInfo.Email
		// mark email verified as true if present (this union uses strings in original struct)
		info.EmailVerified = "true"

		if !isEmailOrHdAllowed(info.Email, info.Hd) {
			return c.JSON(http.StatusUnauthorized, echo.Map{"status": "failed", "error": "email domain not allowed"})
		}
	}
	fmt.Printf("Token info: %+v\n", info)

	// Validate token audience when available
	if utils.Config.GoogleClientID != "" && info.Aud != "" && info.Aud != utils.Config.GoogleClientID {
		return c.JSON(http.StatusUnauthorized, echo.Map{"status": "failed", "error": "invalid token audience"})
	}

	// Validate email
	if info.Email == "" {
		return c.JSON(http.StatusUnauthorized, echo.Map{"status": "failed", "error": "email not present in token"})
	}
	if info.EmailVerified != "true" && info.EmailVerified != "1" {
		return c.JSON(http.StatusUnauthorized, echo.Map{"status": "failed", "error": "email not verified by provider"})
	}

	fmt.Println("Google OAuth for email:", info.Email)
	ctx := c.Request().Context()

	// Fetch user
	user, err := db.Queries.GetUserByEmail(ctx, info.Email)
	if err != nil {
		// User does not exist → create
		var gName string
		if n, derr := extractNameFromIDToken(req.IDToken); derr == nil && n != "" {
			fmt.Println("Extracted Name:", n)
			gName = n
		}
		if gName == "" {
			gName = "User"
		}

		userID := uuid.New()
		err = db.Queries.CreateUser(ctx, sqlc.CreateUserParams{
			ID:               pgtype.UUID{Bytes: userID, Valid: true},
			Email:            info.Email,
			GoogleID:         nil,
			GoogleProfilePic: nil,
			// is_profile_complete is false by default
			// residency is automatically set to 'dayscholar' via DB default
		})
		if err != nil {
			fmt.Println("CreateUser error (GoogleOAuth):", err)
			return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to create user", "detail": err.Error()})
		}

		var namePtr *string
		var regPtr *string
		if parsedName, parsedReg, perr := utils.SplitNameAndReg(gName); perr == nil {
			namePtr = &parsedName
			regPtr = &parsedReg
		} else {
			namePtr = &gName
		}

		err = db.Queries.CompleteUserProfile(ctx, sqlc.CompleteUserProfileParams{
			Email:         info.Email,
			Name:          namePtr,
			RegNo:         regPtr,
			PhoneNo:       nil,
			Gender:        nil,
			HostelBlock:   nil,
			RoomNo:        nil,
			GithubProfile: nil,
		})
		if err != nil {
			fmt.Println("Error setting name:", err)
			return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to update user profile"})
		}

		user, err = db.Queries.GetUserByEmail(ctx, info.Email)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to fetch created user"})
		}
	}

	if !user.ID.Valid {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "invalid user id"})
	}

	// Generate JWT tokens
	userIDStr := uuid.UUID(user.ID.Bytes).String()
	accessToken, refreshToken, err := utils.GenerateTokens(userIDStr, user.Role, user.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "token generation failed"})
	}

	// Save refresh token in Redis
	err = redis.Client.Set(ctx, "auth:refresh:"+userIDStr, refreshToken, 24*time.Hour).Err()
	if err != nil {
		fmt.Println("Warning: failed to store refresh token in Redis:", err)
	}

	// Set cookies in non-development environments. In development we return tokens
	// in JSON so the frontend (localhost:3000) can store them locally (browsers block
	// insecure cross-site cookies when SameSite=None is required).
	fmt.Printf("Issuing tokens - Access: %s, Refresh: %s\n", accessToken, refreshToken)
	if utils.Config.Env != "development" {
		c.SetCookie(utils.RefreshCookie("access_token", accessToken, time.Hour))
		c.SetCookie(utils.RefreshCookie("refresh_token", refreshToken, 24*time.Hour))
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":  "success",
		"message": "login successful",
		"data": echo.Map{
			"user_id":      userIDStr,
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
	// Determine backend callback URL dynamically from request
	base := requestBaseURL(c)
	redirectURI := base + "/auth/google/callback"

	authURL := fmt.Sprintf(
		"https://accounts.google.com/o/oauth2/v2/auth?client_id=%s&redirect_uri=%s&response_type=code&scope=openid+email+profile&access_type=offline&prompt=consent",
		url.QueryEscape(clientID), url.QueryEscape(redirectURI),
	)

	hd := strings.TrimSpace(c.QueryParam("hd"))
	if hd != "" {
		if isDomainAllowed(hd) {
			authURL = authURL + "&hd=" + url.QueryEscape(hd)
		}
	}

	// Allow frontend origin to be passed so callback can redirect back correctly.
	// Prefer explicit `frontend` query param; fallback to Referer header.
	frontend := strings.TrimSpace(c.QueryParam("frontend"))
	if frontend == "" {
		frontend = c.Request().Referer()
	}
	if frontend != "" {
		if u, err := url.Parse(frontend); err == nil {
			origin := u.Scheme + "://" + u.Host
			if isFrontendAllowed(origin) {
				stateObj := map[string]string{"frontend": origin}
				if b, err := json.Marshal(stateObj); err == nil {
					authURL = authURL + "&state=" + url.QueryEscape(base64.RawURLEncoding.EncodeToString(b))
				}
			}
		}
	}

	return c.Redirect(http.StatusFound, authURL)
}

// GoogleAuthCallback handles Google's OAuth callback (code exchange)
func GoogleAuthCallback(c echo.Context) error {
	code := c.QueryParam("code")
	if code == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"status": "failed", "error": "code missing"})
	}

	// parse state to know where to redirect back
	stateEnc := c.QueryParam("state")
	var frontendOrigin string
	if stateEnc != "" {
		if sb, err := base64.RawURLEncoding.DecodeString(stateEnc); err == nil {
			var st map[string]string
			if err := json.Unmarshal(sb, &st); err == nil {
				frontendOrigin = strings.TrimSpace(st["frontend"])
			}
		}
	}

	// Exchange code for tokens
	tokenEndpoint := "https://oauth2.googleapis.com/token"
	data := url.Values{}
	data.Set("code", code)
	data.Set("client_id", utils.Config.GoogleClientID)
	data.Set("client_secret", utils.Config.GoogleClientSecret)
	// redirect_uri must exactly match the one used in the auth request.
	redirectURI := requestBaseURL(c) + "/auth/google/callback"
	data.Set("redirect_uri", redirectURI)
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
		AccessToken  string `json:"access_token"`
		IdToken      string `json:"id_token"`
		ExpiresIn    int    `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to parse token response"})
	}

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

	if !isEmailOrHdAllowed(info.Email, info.Hd) {
		return c.JSON(http.StatusUnauthorized, echo.Map{"status": "failed", "error": "email domain not allowed"})
	}

	var uInfo GoogleUserInfo
	userinfoURL := "https://openidconnect.googleapis.com/v1/userinfo"
	ctx := c.Request().Context()
	reqU, _ := http.NewRequestWithContext(ctx, "GET", userinfoURL, nil)
	if tok.AccessToken != "" {
		reqU.Header.Set("Authorization", "Bearer "+tok.AccessToken)
		uresp, uerr := http.DefaultClient.Do(reqU)
		if uerr == nil {
			defer uresp.Body.Close()
			if uresp.StatusCode == http.StatusOK {
				_ = json.NewDecoder(uresp.Body).Decode(&uInfo)
			}
		}
	}

	user, err := db.Queries.GetUserByEmail(ctx, info.Email)
	if err != nil {

		userID := uuid.New()
		var gID *string
		var gPic *string
		var gName *string
		if info.Sub != "" {
			gID = &info.Sub
		}
		if uInfo.Picture != "" {
			gPic = &uInfo.Picture
		}
		if uInfo.Name != "" {
			gName = &uInfo.Name
		}
		err = db.Queries.CreateUser(ctx, sqlc.CreateUserParams{
			ID:               pgtype.UUID{Bytes: userID, Valid: true},
			Email:            info.Email,
			GoogleID:         gID,
			GoogleProfilePic: gPic,
		})
		if err != nil {
			fmt.Println("CreateUser error (GoogleAuthCallback):", err)
			return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to create user", "detail": err.Error()})
		}

		if gName != nil {
			if parsedName, parsedReg, perr := utils.SplitNameAndReg(*gName); perr == nil {
				if err = db.Queries.CompleteOauth(ctx, sqlc.CompleteOauthParams{
					Email: info.Email,
					Name:  &parsedName,
				}); err != nil {
					fmt.Println("Error setting name in callback:", err)
				}
				if parsedReg != "" {

					if uerr := db.Queries.UpdateRegNo(ctx, sqlc.UpdateRegNoParams{Email: info.Email, RegNo: &parsedReg}); uerr != nil {
						return c.JSON(http.StatusInternalServerError, echo.Map{"status": "failed", "error": "failed to set reg no"})
					}
				}
			} else {
				if err = db.Queries.CompleteOauth(ctx, sqlc.CompleteOauthParams{
					Email: info.Email,
					Name:  gName,
				}); err != nil {
					fmt.Println("Error setting name in callback:", err)
				}
			}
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

	_ = redis.Client.Set(ctx, "auth:refresh:"+userID, refreshToken, 24*time.Hour).Err()

	c.SetCookie(utils.RefreshCookie("access_token", accessToken, time.Hour))
	c.SetCookie(utils.RefreshCookie("refresh_token", refreshToken, 24*time.Hour))

	// Redirect back to frontend. Use frontendOrigin from state if valid, else fall back
	// to configured FrontendURL. For development attach tokens in fragment.
	finalFrontend := strings.TrimRight(frontendOrigin, "/")
	if finalFrontend == "" {
		finalFrontend = strings.TrimRight(utils.Config.FrontendURL, "/")
	}

	// ensure allowed
	if finalFrontend != "" && !isFrontendAllowed(finalFrontend) {
		finalFrontend = ""
	}

	if finalFrontend == "" {
		// fallback: return JSON with tokens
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

	if utils.Config.Env == "development" {
		// put tokens in fragment to avoid them being sent to servers in referrer
		redirectURL := fmt.Sprintf("%s/#auth?access_token=%s&refresh_token=%s", finalFrontend, url.QueryEscape(accessToken), url.QueryEscape(refreshToken))
		return c.Redirect(http.StatusFound, redirectURL)
	}

	return c.Redirect(http.StatusFound, finalFrontend)
}

func extractNameFromIDToken(idToken string) (string, error) {
	parts := strings.Split(idToken, ".")
	if len(parts) < 2 {
		return "", errors.New("invalid id_token")
	}
	payload := parts[1]

	b, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {

		b, err = base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return "", err
		}
	}
	var claims map[string]interface{}
	if err := json.Unmarshal(b, &claims); err != nil {
		return "", err
	}
	if name, ok := claims["name"].(string); ok {
		return name, nil
	}
	return "", nil
}

// isDomainAllowed checks whether a hosted domain is allowed per config
func isDomainAllowed(hd string) bool {
	hd = strings.TrimSpace(hd)
	if hd == "" {
		return false
	}
	// Hardcoded allowed domains to avoid relying on environment variables
	allowed := []string{"vitstudent.ac.in"}
	for _, a := range allowed {
		if strings.EqualFold(strings.TrimSpace(a), hd) {
			return true
		}
	}
	return false
}

// isEmailOrHdAllowed returns true if either hd matches allowed domains or the
// email's domain is in allowed list. This gives flexibility when tokeninfo
// may not include hd.
func isEmailOrHdAllowed(email, hd string) bool {
	// if hd present, prefer it
	if hd = strings.TrimSpace(hd); hd != "" {
		return isDomainAllowed(hd)
	}
	if email == "" {
		return false
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}
	domain := parts[1]
	return isDomainAllowed(domain)
}

// requestBaseURL derives the request's base URL (scheme://host[:port]) using
// standard headers (X-Forwarded-Proto/Host) or the request's TLS flag.
func requestBaseURL(c echo.Context) string {
	req := c.Request()
	scheme := "http"
	if req.TLS != nil {
		scheme = "https"
	}
	if p := req.Header.Get("X-Forwarded-Proto"); p != "" {
		scheme = strings.Split(p, ",")[0]
	}

	host := req.Host
	if fh := req.Header.Get("X-Forwarded-Host"); fh != "" {
		host = strings.Split(fh, ",")[0]
	} else if fh := req.Header.Get("X-Forwarded-Server"); fh != "" {
		host = strings.Split(fh, ",")[0]
	}

	return scheme + "://" + host
}

// isFrontendAllowed returns true for known frontend origins. This prevents
// open redirect abuse. Add any new allowed origins here.
func isFrontendAllowed(origin string) bool {
	origin = strings.TrimRight(strings.TrimSpace(origin), "/")
	if origin == "" {
		return false
	}
	// Allow configured FrontendURL and AdminURL
	if strings.EqualFold(strings.TrimRight(strings.TrimSpace(utils.Config.FrontendURL), "/"), origin) {
		return true
	}
	if strings.EqualFold(strings.TrimRight(strings.TrimSpace(utils.Config.AdminURL), "/"), origin) {
		return true
	}

	return false
}
