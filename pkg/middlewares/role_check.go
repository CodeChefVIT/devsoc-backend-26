package middlewares

import (
	"net/http"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/labstack/echo/v4"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
)

var roleLevel = map[string]int{
	"user":   1,
	"leader": 2,
	"admin":  3,
}

func RoleCheck(Role string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			
			user, ok := c.Get("user").(sqlc.User)
            if !ok {
                 return echo.ErrUnauthorized
             }
			role, ok := c.Get("role").(string)
			if !ok {
				return c.JSON(http.StatusUnauthorized, &models.Response{
					Status: "fail",
					Data: map[string]string{
						"message": "Role missing in context",
					},
				})
			}
			
			uLevel, ok1 := roleLevel[role]
			reqLevel, ok2 := roleLevel[Role]

			if role == "leader"{
               if !user.IsLeader{
				return c.JSON(http.StatusForbidden, &models.Response{
					Status: "fail",
					Data: map[string]string{
						"message": "Invalid Token",
					},
				})
			   }
			}

			if !ok1 || !ok2 {
				return c.JSON(http.StatusForbidden, &models.Response{
					Status: "fail",
					Data: map[string]string{
						"message": "Invalid role",
					},
				})
			}

			if uLevel < reqLevel {
				return c.JSON(http.StatusForbidden, &models.Response{
					Status: "fail",
					Data: map[string]string{
						"message": "Access denied",
					},
				})
			}

			return next(c)
		}
	}
}
