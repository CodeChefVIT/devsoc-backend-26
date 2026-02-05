package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	"github.com/labstack/echo/v4"
)

func teamRoutes(api *echo.Group) {
	teams := api.Group("/teams")
	teams.Use(middlewares.JWTAuth, middlewares.CheckUserBan, middlewares.CheckTeamBan)
	teams.POST("", controllers.CreateTeam)
	teams.PATCH("/:id", controllers.UpdateTeam,middlewares.RoleCheck("leader"))
	teams.POST("/join", controllers.JoinTeam)
	teams.POST("/cancel", controllers.CancelRequest)
	teams.GET("/requests", controllers.GetRequests,middlewares.RoleCheck("leader"))
	teams.POST("/accept", controllers.AcceptRequest,middlewares.RoleCheck("leader"))
	teams.POST("/leave", controllers.Leave)
	teams.POST("/kick", controllers.Kick, middlewares.RoleCheck("leader"))
	teams.POST("/reject", controllers.Reject, middlewares.RoleCheck("leader"))
	teams.GET("/:id", controllers.GetTeam)
	teams.GET("/:id/requests", controllers.GetRequests,middlewares.RoleCheck("leader"))
	teams.GET("/:id/members", controllers.GetTeamMembers )
	teams.POST("/me",controllers.MyRequest, middlewares.JWTAuth)
}
