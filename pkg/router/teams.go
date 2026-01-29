package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/labstack/echo/v4"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
)


func teamRoutes(api *echo.Group) {
	teams := api.Group("/teams")
	teams.POST("", controllers.CreateTeam,middlewares.JWTAuth)
	teams.PATCH("/:id", controllers.UpdateTeam)
}
