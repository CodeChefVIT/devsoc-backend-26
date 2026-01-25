package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/labstack/echo/v4"
)

func authRoutes(api *echo.Group) {
	auth := api.Group("/auth")
	auth.POST("/request-otp", controllers.Signup)
	auth.POST("/verify-otp", controllers.Login)
	auth.POST("/logout", controllers.Logout)
	auth.POST("/refresh", controllers.RefreshToken)
}
