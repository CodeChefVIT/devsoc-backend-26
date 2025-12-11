package router

import (
	"github.com/Advik-Gupta/devsoc-backend-26/pkg/controllers"
	"github.com/labstack/echo/v4"
)

func RegisterRoute(e *echo.Echo) {
	e.GET("/docs", controllers.Docs)
}
