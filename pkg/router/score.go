package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	"github.com/labstack/echo/v4"
)

func ScoreRoutes(api *echo.Group) {
	score := api.Group("/score")
	score.Use(middlewares.JWTAuth, middlewares.RoleCheck("admin"))
	score.POST("", controllers.SetScore)
	score.GET("", controllers.GetAllScores)
	score.GET("/:round", controllers.GetScoresByRound)
	score.GET("/team/:team_id", controllers.GetScoresByTeam)
	//score.PATCH("/:id", controllers.UpdateScore)
	score.DELETE("/:id/:round", controllers.DeleteScore)
}
