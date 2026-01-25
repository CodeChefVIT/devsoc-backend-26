package main

import (
	"context"
	"log"
	"net/http"
	"os"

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
	if err := utils.InitDB(); err != nil {
		log.Fatal(err)
	}

	if err := elastic.InitElasticClient(); err != nil {
		log.Fatal(err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	log.Printf("JWT_SECRET from env: '%s' (length: %d)", jwtSecret, len(jwtSecret))

	// Initialize JWT key AFTER loading .env
	JwtKey := []byte(jwtSecret)

	//             // Verify it's loaded
	if len(JwtKey) == 0 {
		log.Fatal("JWT_SECRET not set in environment")
	}

	log.Printf("JWT Key initialized successfully (length: %d)", len(JwtKey))

	jwtSecret := os.Getenv("JWT_SECRET")
	log.Printf("JWT_SECRET from env: '%s' (length: %d)", jwtSecret, len(jwtSecret))

	// Initialize JWT key AFTER loading .env
	JwtKey := []byte(jwtSecret)

	//             // Verify it's loaded
	if len(JwtKey) == 0 {
		log.Fatal("JWT_SECRET not set in environment")
	}

	log.Printf("JWT Key initialized successfully (length: %d)", len(JwtKey))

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

	// Enable CORS only in development mode
	if os.Getenv("ENV") == "development" {
		e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
			return func(c echo.Context) error {
				origin := c.Request().Header.Get("Origin")
				allowedOrigin := os.Getenv("FRONTEND_URL")
				if origin == allowedOrigin {
					c.Response().Header().Set("Access-Control-Allow-Origin", allowedOrigin)
					c.Response().Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
					c.Response().Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
					c.Response().Header().Set("Access-Control-Allow-Credentials", "true")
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

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port", port)
	e.Logger.Fatal(e.Start(":" + port))
}
