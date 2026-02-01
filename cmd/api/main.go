package main

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/elastic"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/router"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/labstack/echo/v4"
)

func main() {
	// This if-else looks messy but in future if you ever wanna add better error handling you need these

	if err := utils.LoadConfig(); err != nil {
		log.Fatal(err)
	}

	if err := utils.LoadJwtKey(); err != nil {
		log.Fatal(err)
	}

	if err := utils.InitDB(); err != nil {
		log.Fatal(err)
	}

	if err := elastic.InitElasticClient(); err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	if err := elastic.CheckLogsIndex(ctx); err != nil {
		log.Fatal(err)
	}

	if err := redis.InitRedis(); err != nil {
		log.Fatal(err)
	}
	if err := redis.InitRequestManager(); err != nil {
		log.Fatal(err)
	}

	e := echo.New()

	// Enable CORS when FRONTEND_URL is configured. Allow credentials and
	// respond to preflight requests. Must echo exact origin (not '*') so
	// browsers will accept credentials for cross-site cookies.
	allowedOrigin := strings.TrimRight(utils.Config.FrontendURL, "/")
	if allowedOrigin != "" {
		e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
			return func(c echo.Context) error {
				origin := strings.TrimRight(c.Request().Header.Get("Origin"), "/")
				if origin == allowedOrigin {
					hdr := c.Response().Header()
					hdr.Set("Access-Control-Allow-Origin", allowedOrigin)
					hdr.Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
					hdr.Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, Origin")
					hdr.Set("Access-Control-Allow-Credentials", "true")
					if c.Request().Method == "OPTIONS" {
						return c.NoContent(http.StatusNoContent)
					}
				}
				return next(c)
			}
		})
	}

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{
			"status": "devsoc-backend-26 running",
		})
	})
	utils.InitValidator()
	e.Use(middlewares.RequestLogger)
	router.RegisterRoute(e)

	port := utils.Config.Port
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port", port)
	e.Logger.Fatal(e.Start(":" + port))
}
