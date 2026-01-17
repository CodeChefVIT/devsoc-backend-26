package controllers

import (
	"net/http"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/elastic"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/labstack/echo/v4"
)

// GetLogs returns all logs (limit 1000)
func GetLogs(c echo.Context) error {
	logs, err := db.Queries.GetRecentLogs(c.Request().Context(), 1000)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch logs"})
	}
	return c.JSON(http.StatusOK, logs)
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
