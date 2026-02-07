package utils

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

var JwtKey []byte

func LoadJwtKey() error {
	if Config.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET is not set")
	}
	JwtKey = []byte(Config.JWTSecret)
	return nil
}

func GenerateTokens(userID, role, email string) (string, string, error) {
	accessToken, err := CreateJWT(userID, role, email, "access", time.Hour)
	if err != nil {
		return "", "", err
	}
	refreshToken, err := CreateJWT(userID, role, email, "refresh", 24*time.Hour)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

func CreateJWT(userID string, role string, email string, tokenType string, expiry time.Duration) (string, error) {
	t := jwt.New()
	if tokenType == "access" {
		t.Set(jwt.SubjectKey, userID)
		t.Set("role", role)
		t.Set("email", email)
		t.Set("token_type", tokenType)
		t.Set(jwt.IssuedAtKey, time.Now())
		t.Set(jwt.ExpirationKey, time.Now().Add(expiry))
		signed, err := jwt.Sign(t, jwt.WithKey(jwa.HS256, JwtKey))
		return string(signed), err
	}
	t.Set(jwt.SubjectKey, userID)
	t.Set("email", email)
	t.Set("token_type", tokenType)
	t.Set(jwt.IssuedAtKey, time.Now())
	t.Set(jwt.ExpirationKey, time.Now().Add(expiry))
	signed, err := jwt.Sign(t, jwt.WithKey(jwa.HS256, JwtKey))
	return string(signed), err

}

func RefreshCookie(name, token string, maxAge time.Duration) *http.Cookie {
	s := http.SameSiteStrictMode
	// For cross-site auth flows (staging/production), prefer None+Secure.
	if Config.Env != "development" && Config.CookieSecure {
		s = http.SameSiteNoneMode
	}

	cookie := &http.Cookie{
		Name:     name,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   Config.CookieSecure,
		SameSite: s,
		MaxAge:   int(maxAge.Seconds()),
	}

	// Allow overriding domain via COOKIE_DOMAIN env var (useful for staging/production)
	if Config.CookieDomain != "" {
		cookie.Domain = Config.CookieDomain
	}

	return cookie
}

func ClearCookie(c echo.Context, name string) error {
	cookie, err := c.Cookie(name)
	if err != nil || cookie == nil {
		return errors.New("cookie not found")
	}

	s := http.SameSiteLaxMode
	if Config.CookieSecure {
		s = http.SameSiteNoneMode
	}
	clear := &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   Config.CookieSecure,
		MaxAge:   -1,
		SameSite: s,
	}

	if Config.CookieDomain != "" {
		clear.Domain = Config.CookieDomain
	}

	c.SetCookie(clear)
	return nil
}

func ReissueToken(c echo.Context, userID string, role, email, tokenType string, duration time.Duration) error {
	accessToken, err := CreateJWT(userID, role, email, tokenType, duration)
	if err != nil {
		return err
	}
	c.SetCookie(RefreshCookie("access_token", accessToken, time.Hour))
	return nil
}
