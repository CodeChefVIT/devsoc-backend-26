package middlewares

import (
	"net/http"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/labstack/echo/v4"
)

func CheckUserBan(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		user, ok := c.Get("user").(sqlc.User)
		if !ok {
			return c.JSON(http.StatusUnauthorized, &models.Response{
				Status: "fail",
				Data: map[string]string{
					"message": "Jwt is invalid or missing",
				},
			})
		}
		if user.IsBanned {
			return c.JSON(http.StatusForbidden, &models.Response{
				Status: "fail",
				Data: map[string]string{
					"message": "User is Banned",
				},
			})
		}
		return next(c)
	}
}

func CheckTeamBan(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		user, ok := c.Get("user").(sqlc.User)
		if !ok {
			return c.JSON(http.StatusUnauthorized, &models.Response{
				Status:  "fail",
				Message: "Unauthorised",
			})
		}

		team, err := db.Queries.GetTeamByCode(c.Request().Context(), user.TeamID.String())
		if err != nil {
			return c.JSON(http.StatusNotFound, models.Response{
				Status:  "fail",
				Message: "Team not found",
			})
		}
		if team.IsBanned {
			return c.JSON(http.StatusForbidden, models.Response{
				Status:  "fail",
				Message: "Team is banned",
			})
		}
		return next(c)
	}
}
