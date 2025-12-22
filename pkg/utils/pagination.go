package utils

import (
	"strconv"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func ParseLimitAndCursor(c echo.Context,defaultLimit int32) (int32, uuid.UUID, error) {
	limitStr := c.QueryParam("limit")
	cursorStr := c.QueryParam("cursor")

	limit := defaultLimit
	if limitStr != "" {
		lt, err := strconv.Atoi(limitStr)
		if err != nil || lt <= 0 {
			return 0,uuid.Nil,err
		}
		limit = int32(lt)
	}
	var cursor uuid.UUID
	var err error
	if cursorStr == "" {
		cursor = uuid.Nil
	} else {
		cursor, err = uuid.Parse(cursorStr)
		if err != nil {
			return 0, uuid.Nil, err
		}
	}

	return limit, cursor, nil
}


func GetNextCursor(items []sqlc.Idea) uuid.NullUUID {
	if len(items) == 0 {
		return uuid.NullUUID{Valid: false}
	}
	lastID := uuid.Nil
	if items[len(items)-1].ID.Valid {
		lastID = items[len(items)-1].ID.Bytes
	}
	return uuid.NullUUID{
		UUID:  lastID,
		Valid: true,
	}
}
