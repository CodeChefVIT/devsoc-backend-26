package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/labstack/echo/v4"
)

func CommentRoutes(e *echo.Group) {
	comments := e.Group("/comments")

	comments.POST("", controllers.CreateComment)
	comments.PATCH("", controllers.UpdateComment)
	comments.GET("", controllers.GetComment)
	comments.DELETE("", controllers.DeleteComment)
}
