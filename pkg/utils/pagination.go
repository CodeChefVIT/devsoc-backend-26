package utils

import (
	"errors"
	"strconv"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

func ParseLimitAndCursor(c echo.Context,defaultLimit int32) (int32, pgtype.UUID, error) {
	limitStr := c.QueryParam("limit")
	cursorStr := c.QueryParam("cursor")

	limit := defaultLimit
	if limitStr != "" {
		lt, err := strconv.Atoi(limitStr)
		if err != nil || lt <= 0 {
			return 0,pgtype.UUID{},errors.New("invalid limit")
		}
		limit = int32(lt)
	}
	var cursor pgtype.UUID
	if cursorStr == "" {
		cursor = pgtype.UUID{Valid: false}
	} else {
		if err := cursor.Scan(cursorStr); err != nil {
			return 0, pgtype.UUID{}, errors.New("invalid cursor")
		}
	}

	return limit, cursor, nil
}


func GetNextCursor(items []sqlc.Idea) pgtype.UUID{
	if len(items) == 0 {
		return pgtype.UUID{Valid: false}
	}
	last := items[len(items)-1].ID
	if !last.Valid {
			return pgtype.UUID{Valid: false}
		}
		return last
	}
func GetNextUserCursor(users []sqlc.GetAllUsersRow) pgtype.UUID {
	if len(users) == 0 {
		return pgtype.UUID{Valid: false}
	}

	last := users[len(users)-1].ID
	if !last.Valid {
		return pgtype.UUID{Valid: false}
	}

	return last
}

