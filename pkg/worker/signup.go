package worker 
import (
	"fmt"
	"context"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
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
	userID := uuid.New()
	err = db.Queries.CreateUser(ctx, sqlc.CreateUserParams{
		ID:               pgtype.UUID{Bytes: userID, Valid: true},
		Email:            email,
		GoogleID:         nil,
		GoogleProfilePic: nil,
	})
	if err != nil {
		return "", err
	}
	return "", nil
}