package controllers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/elastic"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/labstack/echo/v4"
)

// GetLogs returns all logs (limit 1000)
func GetLogs(c echo.Context) error {
	logs, err := db.Queries.GetRecentLogs(c.Request().Context(), 1000)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch logs"})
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
		if l.CreatedBy.Valid {
			s := l.CreatedBy.String
			createdBy = &s
		}

		createdAt := ""
		if l.CreatedAt.Valid {
			createdAt = l.CreatedAt.Time.Format(time.RFC3339)
		}

		resp = append(resp, dto.Log{
			ID:        l.ID.String(),
			Type:      l.Type,
			Body:      body,
			CreatedBy: createdBy,
			CreatedAt: createdAt,
		})
	}

	return c.JSON(http.StatusOK, resp)
}

func GetLog(c echo.Context) error {

	query := c.QueryParam("q")

	if query == "" {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: "The search query is required to search the logs!",
		})
	}

	logs, err := elastic.SearchLogs(c.Request().Context(), query)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, logs)

}
