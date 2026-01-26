package router

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/seeder"
	"github.com/labstack/echo/v4"
)

func seedRoutes(api *echo.Group, q *sqlc.Queries) {
	seed := api.Group("/seed")
	seed.GET("/users", seeder.SeedUsers)
	seed.POST("/signup-mock", seeder.SignUp)
	seed.POST("/request-mock", seeder.MockRequestOTP)
}
