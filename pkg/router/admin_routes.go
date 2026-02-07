package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/labstack/echo/v4"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
)

func AdminRoutes(api *echo.Group) {
	admin := api.Group("/admin")
	// admin.Use(middlewares.JWTAuth)
	admin.Use(middlewares.JWTAuth, middlewares.RoleCheck("admin"))

	// ideas
	admin.GET("/ideas/filter", controllers.GetIdeasByTrack)
	admin.GET("/ideas", controllers.GetAllIdeas)
	admin.GET("/ideas/:id", controllers.GetIdea)

	// misc
	admin.GET("/leaderboard", controllers.GetLeaderBoard)
	admin.GET("/panels", controllers.GetPanels)

	// logs
	admin.GET("/logs/all", controllers.GetLogs)
	admin.GET("/logs/search", controllers.GetLog)

	// board-only routes
	admin.POST("/panels", controllers.UploadPanelsCSV)
	admin.DELETE("/panels/:panel_no", controllers.DeletePanel)
	admin.POST("/panels/add-member", controllers.AddPanelMember)
	admin.DELETE("/panels/members", controllers.DeletePanelMember)

	// team & user routes
	admin.GET("/team", controllers.GetAllTeams)
	admin.GET("/team/export/csv", controllers.DownloadTeamsCSV)
	admin.GET("/team/leader/:id", controllers.GetTeamLeaderByID)
	admin.GET("/teams/track/:track", controllers.GetTeamsByTrack)
	admin.GET("/users", controllers.GetAllUsers)
	admin.GET("/user/:email", controllers.GetUserByEmail)
	admin.GET("/users/:gender", controllers.GetUsersByGender)
	admin.GET("/team/:id", controllers.GetTeamAdmin)
	//// teams.GET("/:id", controllers.GetTeam) this was in teams routes but i alr c a function above idk

	// moderation
	admin.POST("/ban", controllers.BanUser)
	admin.POST("/unban", controllers.UnbanUser)
	admin.PATCH("/team/:id/ban", controllers.ToggleTeamBan) // wtvr current ban status is just toggle it

	admin.GET("/logs/all", controllers.GetLogs)
	admin.GET("/logs/search", controllers.GetLog)
	admin.POST("/whylastminute", controllers.IncrementTeamRound)

	// submission routes
	admin.GET("/submission/team/:team_id", controllers.GetSubmissionByTeam)
	admin.GET("/submissions", controllers.GetAllSubmissions)
    
	
}
