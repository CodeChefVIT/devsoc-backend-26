package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/labstack/echo/v4"
)

func authRoutes(api *echo.Group) {
	auth := api.Group("/auth")
	auth.POST("/signup", controllers.Signup)
	auth.POST("/login", controllers.Login)
	auth.GET("/me", controllers.AuthMe)
	auth.GET("/google", controllers.GoogleAuthStart)
	auth.GET("/google/callback", controllers.GoogleAuthCallback)
	auth.POST("/google", controllers.GoogleOAuth)
	auth.POST("/logout", controllers.Logout)
	auth.POST("/refresh", controllers.RefreshToken)
}
