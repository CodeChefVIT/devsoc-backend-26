package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/handlers"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	"github.com/labstack/echo/v4"
)

func authRoutes(api *echo.Group) {
	auth := api.Group("/auth")
	auth.POST("/request-otp", handlers.RequestOTP)
	auth.POST("/verify-otp", handlers.VerifyOTP)
	auth.POST("/refresh", controllers.RefreshToken)
	auth.POST("/logout", controllers.Logout, middlewares.JWTAuth)
}
