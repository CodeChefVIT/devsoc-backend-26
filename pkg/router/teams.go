package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	"github.com/labstack/echo/v4"
)

func teamRoutes(api *echo.Group) {
	teams := api.Group("/teams")
	teams.POST("", controllers.CreateTeam, middlewares.JWTAuth)
	teams.PATCH("/:id", controllers.UpdateTeam)
	teams.POST("/join", controllers.JoinTeam, middlewares.JWTAuth)
	teams.POST("/cancel", controllers.CancelRequest, middlewares.JWTAuth)
	teams.GET("/requests", controllers.GetRequests, middlewares.JWTAuth)
	teams.POST("/accept", controllers.AcceptRequest, middlewares.JWTAuth,middlewares.RoleCheck("leader"))
	teams.POST("/leave", controllers.Leave, middlewares.JWTAuth)
	teams.POST("/kick", controllers.Kick, middlewares.JWTAuth)
	teams.POST("/reject", controllers.Reject, middlewares.JWTAuth)
	teams.GET("/:id", controllers.GetTeam)
	teams.GET("/:id/requests", controllers.GetRequests, middlewares.JWTAuth)
	teams.GET("/:id/members", controllers.GetTeamMembers, middlewares.JWTAuth)
	teams.POST("/me",controllers.MyRequest, middlewares.JWTAuth)
}
