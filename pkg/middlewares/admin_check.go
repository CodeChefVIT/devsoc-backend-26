package middlewares

import(
	"net/http"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/labstack/echo/v4"
)

func CheckIsAdmin(next echo.HandlerFunc)echo.HandlerFunc{
	return func(c echo.Context) error{
		user, ok := c.Get("user").(sqlc.User)
		if !ok{
			return c.JSON(http.StatusUnauthorized, &models.Response{
				Status:"fail",
				Data: map[string]string{
					"message": "Jwt is invalid or missing",
				},
			})
		}
		if user.Role != "admin"{
			return c.JSON(http.StatusForbidden,&models.Response{
				Status:"fail",
				Data: map[string]string{
					"message":"Access Denied. Admin Authorisation Required",
				},
			})
		}
		return next(c)
	}
}

