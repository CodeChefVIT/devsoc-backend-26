package utils

import(
	"net/http"
	"encoding/csv"
	"github.com/labstack/echo/v4"

)

func WriteCSVResponse(c echo.Context, output [][]string) error {
	c.Response().Header().Set("Content-Type", "text/csv")
	c.Response().Header().Set("Content-Disposition", "attachment;filename=signup_results.csv")
	
	writer := csv.NewWriter(c.Response())
	for _, row := range output {
		if err := writer.Write(row); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "Failed to write CSV")
		}
	}
	writer.Flush()

	if err := writer.Error(); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to write CSV")
	}

	return nil
}