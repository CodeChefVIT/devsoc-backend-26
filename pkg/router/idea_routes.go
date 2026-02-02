package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	"github.com/labstack/echo/v4"
)

func IdeaRoutes(api *echo.Group) {
	idea := api.Group("/idea")
	idea.Use(middlewares.JWTAuth)

	//idea.GET("/", controllers.GetallIdeas)
	idea.GET("/team", controllers.GetIdeaByTeamID)
	idea.POST("/create", controllers.CreateIdea)
	idea.PUT("/update", controllers.UpdateIdea)
}
