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
	"github.com/labstack/echo/v4/middleware"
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

	allowedOrigin := strings.TrimRight(utils.Config.FrontendURL, "/")
	if allowedOrigin != "" {
		cfg := middleware.CORSConfig{
			AllowOrigins:     []string{allowedOrigin},
			AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
			AllowHeaders:     []string{"Content-Type", "Authorization", "X-Requested-With", "Origin", "Accept"},
			AllowCredentials: true,
		}

		cfg.AllowOriginFunc = func(origin string) (bool, error) {
			if origin == allowedOrigin {
				return true, nil
			}
			if strings.HasPrefix(origin, allowedOrigin) {
				return true, nil
			}
			return false, nil
		}

		e.Use(middleware.CORSWithConfig(cfg))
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
