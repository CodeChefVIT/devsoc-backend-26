package utils

import (
	//"fmt"
	"os"
	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

var jwtKey = []byte(os.Getenv("JWT_SECRET"))

// Access token (1 ghanta)
func CreateAccessToken(user *sqlc.User) (string, error) {
	t := jwt.New()

	t.Set(jwt.SubjectKey, user.ID.Bytes)
	t.Set("user_id", user.ID.Bytes)
	t.Set("email", user.Email)
	t.Set("role", user.Role)
	t.Set("token_type", "access")
	t.Set(jwt.IssuedAtKey, time.Now())
	// set access token expiry to 1 hour
	t.Set(jwt.ExpirationKey, time.Now().Add(1*time.Hour))

	signed, err := jwt.Sign(t, jwt.WithKey(jwa.HS256, jwtKey))
	return string(signed), err
}

// Refresh token (2 hours)
func CreateRefreshToken(user *sqlc.User) (string, error) {
	t := jwt.New()

	t.Set(jwt.SubjectKey, user.ID.Bytes)
	t.Set("user_id", user.ID.Bytes)
	t.Set("email", user.Email)
	t.Set("token_type", "refresh")
	t.Set(jwt.IssuedAtKey, time.Now())
	// set refresh token expiry to 2 ghante
	t.Set(jwt.ExpirationKey, time.Now().Add(2*time.Hour))

	signed, err := jwt.Sign(t, jwt.WithKey(jwa.HS256, jwtKey))
	return string(signed), err
}

// Legacy function for backward compatibility ----------------------------- @soham what to do bout this
func CreateJWT(userID string, email string) (string, error) {
	t := jwt.New()
	//fmt.Println("Warning: Legacy function called.")-------------------------added this, agar chahiye ho uncomment it
	t.Set(jwt.SubjectKey, userID)
	t.Set("email", email)
	t.Set(jwt.IssuedAtKey, time.Now())
	t.Set(jwt.ExpirationKey, time.Now().Add(24*time.Hour))

	signed, err := jwt.Sign(t, jwt.WithKey(jwa.HS256, jwtKey))
	return string(signed), err
}
