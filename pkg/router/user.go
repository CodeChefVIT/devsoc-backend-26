package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	"github.com/labstack/echo/v4"
)

func UserRoutes(api *echo.Group) {
	user := api.Group("/user")

	user.POST("/submit", controllers.CreateSubmission, middlewares.JWTAuth)
	user.PATCH("/submit", controllers.UpdateSubmission, middlewares.JWTAuth)
	user.GET("/submit", controllers.GetSubmission) // Auth skipped for testing
	user.POST("/join", controllers.JoinTeam, middlewares.JWTAuth)
	user.POST("/cancel", controllers.CancelRequest, middlewares.JWTAuth)
	user.GET("/requests", controllers.GetRequests, middlewares.JWTAuth)
	user.POST("/accept", controllers.AcceptRequest, middlewares.JWTAuth)
	
	user.GET("/me",controllers.GetMe,middlewares.JWTAuth);
	user.POST("/completeProfile",controllers.CompleteProfile,middlewares.JWTAuth);
}
