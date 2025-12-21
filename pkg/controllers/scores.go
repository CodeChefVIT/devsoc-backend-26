package controllers

import (
	//"net/http"
	// "github.com/CodeChefVIT/devsoc-backend-26/internal/db"
	// "github.com/CodeChefVIT/devsoc-backend-26/internal/db/sqlc"
	// "github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	// "github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	// "github.com/google/uuid"
	// "github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)
func SetScore(c echo.Context) error {
	 return c.JSON(200, echo.Map{
	 	"message": "router chal gayaaa",
	 })
}