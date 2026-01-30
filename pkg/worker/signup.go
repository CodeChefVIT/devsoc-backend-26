package worker 
import (
	"fmt"
	"context"
	"time"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

)

func SignupUser(ctx context.Context, email string) (string, error) {
	exists, err := db.Queries.UserExistsByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if exists {
		return "", fmt.Errorf("user already exists")
	}
	secret, _ := utils.GeneratePass()
	hashedSecret := utils.HashPass(secret)
	userID := uuid.New()
	err = db.Queries.CreateUser(ctx, sqlc.CreateUserParams{
		ID:       pgtype.UUID{Bytes: userID, Valid: true},
		Email:    email,
		PassHash: hashedSecret,
	})
	if err != nil {
		return "", err
	}
	if err := db.Queries.MarkUserAsVerified(ctx, email); err != nil {
		return "", err
	}
	key := "auth:secret:" + email
	err = redis.Client.Set(ctx, key, hashedSecret, 7*24*time.Hour).Err()
	if err != nil {
		return "", err
	}

	return secret, nil
}