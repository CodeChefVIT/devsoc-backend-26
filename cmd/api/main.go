package main

import (
	"context"
	"log"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/elastic"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/router"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	emiddleware "github.com/labstack/echo/v4/middleware"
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
		log.Println("Elastic not available, continuing without Elasticsearch:", err)
	} else {
		ctx := context.Background()
		if err := elastic.CheckLogsIndex(ctx); err != nil {
			log.Println("Failed to check/create logs index:", err)
		}
	}

	if err := redis.InitRedis(); err != nil {
		log.Fatal(err)
	}
	if err := redis.InitRequestManager(); err != nil {
		log.Fatal(err)
	}

	e := echo.New()

    

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{
			"status": "devsoc-backend-26 running",
		})
	})
	utils.InitValidator()
	e.Use(middlewares.RequestLogger)

	// Enable CORS when FRONTEND_URL is configured. In some deployments
	// nginx may handle CORS, but we also allow the backend to set it so
	// localhost and other origins can interact with the API when needed.
	corsOrigin := utils.Config.FrontendURL
	if corsOrigin != "" {
		corsConfig := emiddleware.CORSWithConfig(emiddleware.CORSConfig{
			AllowOrigins:     []string{corsOrigin},
			AllowMethods:     []string{echo.GET, echo.HEAD, echo.PUT, echo.PATCH, echo.POST, echo.DELETE},
			AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
			AllowCredentials: true,
		})
		e.Use(corsConfig)
		log.Println("CORS enabled for origin:", corsOrigin)
	}
	router.RegisterRoute(e)

	port := utils.Config.Port
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port", port)
	e.Logger.Fatal(e.Start(":" + port))
}
