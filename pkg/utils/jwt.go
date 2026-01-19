package utils

import (
	"os"
	"time"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"net/http"
)

var jwtKey = []byte(os.Getenv("JWT_SECRET"))

func GenerateTokens(userID, email string) (string, string, error) {
	accessToken, err := CreateJWT(userID, email, "access", time.Hour)
	if err != nil {
		return "", "", err
	}
	refreshToken, err := CreateJWT(userID, email, "refresh", 24*time.Hour)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

func CreateJWT(userID string, email string, tokenType string, expiry time.Duration) (string, error) {
	t := jwt.New()

	t.Set(jwt.SubjectKey, userID)
	t.Set("email", email)
	t.Set("token_type", tokenType)
	t.Set(jwt.IssuedAtKey, time.Now())
	t.Set(jwt.ExpirationKey, time.Now().Add(expiry))

	signed, err := jwt.Sign(t, jwt.WithKey(jwa.HS256, jwtKey))
	return string(signed), err
}
func AccessCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name:     "access_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   int(time.Hour.Seconds()),
	}
}

func RefreshCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name:     "refresh_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   int((24 * time.Hour).Seconds()),
	}
}