package controllers

import (
	"net/http"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)
func GetIdeasByTrack(c echo.Context) error {
	ctx := c.Request().Context()
	search := c.QueryParam("search")
	limit, cursorID, err := utils.ParseLimitAndCursor(c, 10)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}
	var searchText pgtype.Text
	if search != "" {
		searchText.String = search
		searchText.Valid = true
	} else {
		searchText.Valid = false
	}
	var cursorPg pgtype.UUID
	if cursorID != uuid.Nil {
		cursorPg = pgtype.UUID{
			Bytes: cursorID, 
			Valid: true,
		}
	} else {
		cursorPg.Valid = false
	}
	ideas, err := db.Queries.GetIdeasByTrack(ctx, sqlc.GetIdeasByTrackParams{
		Column1: search,
		Column2: cursorPg,
		Column3: int32(limit),
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}
	nextCursor := utils.GetNextCursor(ideas)
	return c.JSON(http.StatusOK, &models.Response{
		Status:  "success",
		Message: "ideas fetched successfully",
		Data: map[string]interface{}{
			"ideas":       ideas,
			"next_cursor": nextCursor,
		},
	})
}
