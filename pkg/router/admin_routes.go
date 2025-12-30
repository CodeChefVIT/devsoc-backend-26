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
	admin.GET("/panels", controllers.GetPanels)
	//board only routes
	admin.POST("/panels", controllers.UploadPanelsCSV)
	admin.DELETE("/panels/:panel_no", controllers.DeletePanel)
	admin.POST("/panels/add-member", controllers.AddPanelMember)
	admin.DELETE("/panels/members",controllers.DeletePanelMember)

	admin.GET("/team/leader/:id", controllers.GetTeamLeaderByID)
	admin.GET("/teams/track/:track", controllers.GetTeamsByTrack)
	admin.GET("/users", controllers.GetAllUsers)
	admin.GET("/user/:email", controllers.GetUserByEmail)
	admin.GET("/users/:gender", controllers.GetUsersByGender)
  admin.GET("/team/:id", controllers.GetTeamAdmin)



	admin.POST("/ban", controllers.BanUser)
	admin.POST("/unban", controllers.UnbanUser)


	admin.POST("/ban/team", controllers.BanTeam)
	admin.POST("/unban/team", controllers.UnBanTeam)
}

