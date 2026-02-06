package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/controllers"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/seeder"
	"github.com/labstack/echo/v4"
)

func seedRoutes(api *echo.Group, q *sqlc.Queries) {
	_ = q // I'm just ignoring the param here coz the problem output is annoying me idk why this is there
	seed := api.Group("/seed")
	seed.Use(middlewares.JWTAuth, middlewares.RoleCheck("admin"))
	seed.GET("/users", seeder.SeedUsers)
	seed.POST("/signup-bulk",controllers.BulkSignup)
	// seed.POST("/signup-mock", seeder.SignUp)
	// seed.POST("/request-mock", seeder.MockRequestOTP)
}
