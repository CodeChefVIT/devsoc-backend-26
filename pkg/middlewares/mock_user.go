package middlewares

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

func ToPgUUIDFromString(id string) (pgtype.UUID, error) {
	u, err := uuid.Parse(id)
	if err != nil {
		return pgtype.UUID{}, err
	}
	return pgtype.UUID{
		Bytes: u,
		Valid: true,
	}, nil
}


func MockUser() echo.MiddlewareFunc {

	userID, _ := ToPgUUIDFromString("11111111-1111-1111-1111-111111111111")

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {

			c.Set("user", sqlc.User{
				ID:                userID,
				TeamID:            pgtype.UUID{Valid: false},
				Email:             "test@vitstudent.ac.in",
				IsVerified:        true,
				IsProfileComplete: false,
				IsBanned:          false,
				IsLeader:          false,
			})

			return next(c)
		}
	}
}
