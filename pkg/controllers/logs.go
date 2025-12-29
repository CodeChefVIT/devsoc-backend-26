package controllers

import (
	"net/http"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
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
