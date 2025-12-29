package controllers
import (
	"net/http"
	"github.com/labstack/echo/v4"
	"fmt"
)
	func Test(c echo.Context) error {
	var email = c.Get("email").(string)
	var userID = c.Get("userID").(string)
	fmt.Println("Email:", email)
	fmt.Println("UserID:", userID)
		return c.JSON(http.StatusOK, echo.Map{"message": "Test endpoint working!"})
	}