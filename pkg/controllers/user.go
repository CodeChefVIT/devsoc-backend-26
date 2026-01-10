package controllers
import (
	"net/http"
	"time"	
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/labstack/echo/v4"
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
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "invalid request",
		})
	}
	userKey := email
	teamKey := req.TeamCode 
	ok, err := redis.RequestManager.SetNX(ctx,userKey,req.TeamCode,30*time.Minute).Result()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "failed to process request",
		})
	}
	if !ok {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "you already have a pending join request",
		})
	}
	if err := redis.RequestManager.SAdd(ctx,teamKey,email,).Err();
	   err != nil {
		redis.RequestManager.Del(ctx, userKey)
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "failed to join team",
		})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"message": "join request sent",
	})
}

func CancelRequest(c echo.Context) error {
	ctx := c.Request().Context()
	email, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{	
			"message": "Unauthorized",
		})
	}
	userKey := email
	teamCode, err := redis.RequestManager.Get(ctx,userKey).Result()
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "no pending join request found",
		})
	}
	teamKey := teamCode
	if err := redis.RequestManager.Del(ctx, userKey).Err(); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "failed to cancel request",
		})
	}
	if err := redis.RequestManager.SRem(ctx,teamKey,email).Err(); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "failed to cancel request",
		})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "join request cancelled",
	})
}
