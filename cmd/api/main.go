package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/elastic"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/middlewares"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/router"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/labstack/echo/v4"
	emiddleware "github.com/labstack/echo/v4/middleware"
)

func main() {

	if err := utils.LoadConfig(); err != nil {
		log.Fatal(err)
	}

	if err := utils.LoadJwtKey(); err != nil {
		log.Fatal(err)
	}

	utils.InitServerContext()

	if err := utils.InitDB(); err != nil {
		log.Fatal(err)
	}

	if err := elastic.InitElasticClient(); err != nil {
		log.Println("Elastic not available, continuing without Elasticsearch:", err)
	} else {
		if err := elastic.CheckLogsIndex(utils.ServerContext()); err != nil {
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

		select {
		case <-utils.ServerContext().Done():
			return c.JSON(503, map[string]string{"status": "shutting_down"})
		default:
			return c.JSON(200, map[string]string{"status": "devsoc-backend-26 running"})
		}
	})
	utils.InitValidator()
	e.Use(middlewares.RequestLogger)

	// Enable CORS when FRONTEND_URL or ADMIN_URL is configured and NOT in production.
	// In production the hosting/proxy is expected to set CORS headers.
	corsOrigins := []string{}
	if strings.TrimSpace(utils.Config.FrontendURL) != "" {
		corsOrigins = append(corsOrigins, strings.TrimRight(strings.TrimSpace(utils.Config.FrontendURL), "/"))
	}
	if strings.TrimSpace(utils.Config.AdminURL) != "" {
		corsOrigins = append(corsOrigins, strings.TrimRight(strings.TrimSpace(utils.Config.AdminURL), "/"))
	}

	if len(corsOrigins) > 0 && utils.Config.Env != "production" {
		corsConfig := emiddleware.CORSWithConfig(emiddleware.CORSConfig{
			AllowOrigins:     corsOrigins,
			AllowMethods:     []string{echo.GET, echo.HEAD, echo.PUT, echo.PATCH, echo.POST, echo.DELETE},
			AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
			AllowCredentials: true,
		})
		e.Use(corsConfig)
		log.Println("CORS enabled for origins:", corsOrigins)
	} else if utils.Config.Env == "production" {
		log.Println("Production ENV detected: skipping backend CORS (expecting external proxy)")
	}
	router.RegisterRoute(e)

	port := utils.Config.Port
	if port == "" {
		port = "8080"
	}

	serverErrCh := make(chan error, 1)
	go func() {
		log.Println("Server running on port", port)
		serverErrCh <- e.Start(":" + port)
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	select {
	case s := <-sig:
		log.Println("Received signal, shutting down:", s)
	case err := <-serverErrCh:
		if err != nil {
			log.Println("Server error, shutting down:", err)
		}
	}

	utils.StopServerContext()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(shutdownCtx); err != nil {
		log.Println("Error shutting down server:", err)
	}

	db.Close()
	if err := redis.Close(); err != nil {
		log.Println("Error closing redis client:", err)
	}
	if err := redis.CloseRequestManager(); err != nil {
		log.Println("Error closing redis request manager:", err)
	}

	log.Println("Shutdown complete")
}
