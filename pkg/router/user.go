package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	"github.com/labstack/echo/v4"
)

func UserRoutes(api *echo.Group) {
	user := api.Group("/user")
    user.Use(middlewares.JWTAuth,middlewares.CheckUserBan)
	user.POST("/submit", controllers.CreateSubmission)
	user.PATCH("/submit", controllers.UpdateSubmission)
	user.GET("/submit", controllers.GetSubmission)
	user.GET("/me", controllers.GetMe)
	user.POST("/completeprofile", controllers.CompleteProfile)
	user.POST("/update",controllers.UpdateProfile)
}
