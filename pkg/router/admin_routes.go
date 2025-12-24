package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	// "github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	"github.com/labstack/echo/v4"
)

func AdminRoutes(api *echo.Group) {
	admin := api.Group("/admin")
	// admin.Use(middlewares.CheckIsAdmin,middlewares.CheckIsPanel)
	// admin.Use(middlewares.JWTAuth)

	admin.GET("/ideas/filter", controllers.GetIdeasByTrack)
	admin.GET("/ideas", controllers.GetAllIdeas)
	admin.GET("/leaderboard", controllers.GetLeaderBoard)

	admin.GET("/users", controllers.GetAllUsers)
	admin.GET("/user/:email", controllers.GetUserByEmail)
	admin.GET("/users/:gender", controllers.GetUsersByGender)
//	admin.POST("/ban", controllers.BanUser)
	admin.GET("/teams/:id", controllers.GetTeam)
	admin.GET("/team/leader/:id", controllers.GetTeamLeaderByID)
	admin.GET("/teams/track/:track", controllers.GetTeamsByTrack)
}
