package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/labstack/echo/v4"
)

func teamRoutes(api *echo.Group) {
	teams := api.Group("/teams")

	teams.POST("", controllers.CreateTeam)
	teams.PATCH("/:id", controllers.UpdateTeam)
}
