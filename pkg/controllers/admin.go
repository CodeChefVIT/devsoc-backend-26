package controllers

import (
	"net/http"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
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
	ideas, err := db.Queries.GetIdeasByTrack(ctx, sqlc.GetIdeasByTrackParams{
		Column1: search,
		Column2: cursorID,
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
			"next_cursor": nextCursor, // just to check cursor pagination
		},
	})
}



func GetAllIdeas(c echo.Context)error{
	ctx := c.Request().Context()
	limit, cursor, e := utils.ParseLimitAndCursor(c, 10)
	if e!=nil{
		return c.JSON(http.StatusBadRequest,&models.Response{
			Status: "fail",
			Message: e.Error(),
		})
	}
	idea, err := db.Queries.GetAllIdeas(ctx, sqlc.GetAllIdeasParams{
		ID: cursor,
		Column2:limit,
	})
	if err!=nil{
		return c.JSON(http.StatusInternalServerError,&models.Response{
			Status: "error",
			Message:err.Error(),
		})
	}
	return c.JSON(http.StatusOK, &models.Response{
		Status:"success",
		Data:idea,
	})
}


