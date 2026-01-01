package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/labstack/echo/v4"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
)

func UserRoutes(api *echo.Group) {
	user := api.Group("/user")

	user.POST("/submit", controllers.CreateSubmission,middlewares.JWTAuth)
	user.PATCH("/submit", controllers.UpdateSubmission,middlewares.JWTAuth)
}
