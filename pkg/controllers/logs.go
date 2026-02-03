package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/elastic"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/labstack/echo/v4"
)

// GetLogs returns all logs (limit 1000)
func GetLogs(c echo.Context) error {
	logs, err := db.Queries.GetRecentLogs(c.Request().Context(), 1000)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "failed to fetch logs",
		})
	}

	var resp []dto.Log
	for _, l := range logs {
		var body interface{}
		if len(l.Body) > 0 {
			if err := json.Unmarshal(l.Body, &body); err != nil {
				// fallback to raw string when invalid JSON
				body = string(l.Body)
			}
		}

		var createdBy *string
		if l.CreatedBy != nil {
			createdBy = l.CreatedBy
		}

		resp = append(resp, dto.Log{
			ID:        l.ID.String(),
			Type:      l.Type,
			Body:      body,
			CreatedBy: createdBy,
			CreatedAt: l.CreatedAt.Time,
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Data:    resp,
	})
}

func GetLog(c echo.Context) error {

	query := c.QueryParam("q")

	if query == "" {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "The search query is required to search the logs!",
		})
	}

	logs, err := elastic.SearchLogs(c.Request().Context(), query)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Could not search for logs in elastic client",
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Data:    logs,
	})

}
