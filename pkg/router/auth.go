package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	//"github.com/CodeChefVIT/devsoc-backend-26/pkg/handlers"
	"github.com/labstack/echo/v4"
)

func authRoutes(api *echo.Group) {
	auth := api.Group("/auth")
	auth.POST("/request-otp", controllers.RequestOTP)
	auth.POST("/verify-otp", controllers.VerifyOTP)
	auth.POST("/logout",controllers.Logout)
	auth.POST("/refresh", controllers.RefreshToken)

	auth.POST("/completeProfile",controllers.CompleteProfile,middlewares.MockUser());
}
