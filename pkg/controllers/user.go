package controllers

import (
	"net/http"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/labstack/echo/v4"
	"fmt"
)
func JoinTeam(c echo.Context) error {
	ctx := c.Request().Context()
	email, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"message": "Unauthorized",
		})
	}
	var req dto.JoinTeamRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid request"})
	}
	fmt.Println(email,req.TeamCode)
	err := redis.RequestManager.SAdd(ctx,req.TeamCode,email).Err()
	
    if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to join team"})
   }
   return c.JSON(http.StatusOK, echo.Map{"message": "join request sent"})
 

}