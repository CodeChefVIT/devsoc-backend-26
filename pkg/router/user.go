package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	"github.com/labstack/echo/v4"                                        //wasted 1 hr on ts, wasnt even a bug ;(
)

func UserRoutes(api *echo.Group) {
	user := api.Group("/user")

	user.POST("/submit", controllers.CreateSubmission, middlewares.JWTAuth)
	user.PATCH("/submit", controllers.UpdateSubmission, middlewares.JWTAuth)
}
