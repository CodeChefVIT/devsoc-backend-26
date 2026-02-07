package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/labstack/echo/v4"
)

func RegisterRoute(e *echo.Echo) {
	if utils.Config.Env != "production" {
		e.GET("/docs", controllers.Docs)
	}

	api := e.Group("")
  
	teamRoutes(api)
	seedRoutes(api, nil)
	authRoutes(api)
	ScoreRoutes(api)
	CommentRoutes(api)
	AdminRoutes(api)
	UserRoutes(api)
	IdeaRoutes(api)
}
