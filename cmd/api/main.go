package main

import (
	"log"
	"os"

	"github.com/Advik-Gupta/devsoc-backend-26/pkg/router"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	e := echo.New()

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{
			"status": "devsoc-backend-26 running",
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	router.RegisterRoute(e)

	log.Println("Server running on port", port)
	e.Logger.Fatal(e.Start(":" + port))
}
