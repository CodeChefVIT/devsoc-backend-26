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
	admin.PUT("/panels/update-member", controllers.UpdatePanelMember)
	admin.DELETE("/panels/members", controllers.DeletePanelMember)

	// Logs route (full logs)
	admin.GET("/logs", controllers.GetLogs)
}
