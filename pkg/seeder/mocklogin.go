package seeder

/*
import (
	"fmt"
	"net/http"
	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

func MockRequestOTP(c echo.Context) error {
	ctx := c.Request().Context()

	var req dto.RequestOTP
	if err := c.Bind(&req); err != nil || req.Email == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Invalid email",
		})
	}
	// _, err := db.Queries.UserExistsByEmail(ctx, req.Email)
	// if err != nil {
	// 	return c.JSON(http.StatusInternalServerError, echo.Map{
	// 		"message": "Internal server error",
	// 	})
	// }
	// if !userExists {
	// 	return c.JSON(http.StatusNotFound, echo.Map{
	// 		"message": "User not found",
	// 	})
	// }
	key := "otp:" + req.Email
	exists, err := redis.Client.Exists(ctx, key).Result()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Internal server error",
		})
	}
	if exists == 1 {
		return c.JSON(http.StatusTooManyRequests, echo.Map{
			"message": "OTP already sent. Please wait before requesting again.",
		})
	}
	otp, err := utils.GenerateOTP()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Failed to generate OTP",
		})
	}
	hashedOTP := utils.HashOTP(otp)
	if err := redis.Client.Set(
		ctx,
		key,
		hashedOTP,
		5*time.Minute,
	).Err(); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Internal server error",
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "your OTP is " + otp,
	})
}
func SignUp(c echo.Context) error {
	ctx := c.Request().Context()

	var req dto.SignUp
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Invalid request payload",
		})
	}
	exists, err := db.Queries.UserExistsByEmail(ctx, req.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Internal server error",
		})
	}

	if exists {
		return c.JSON(http.StatusConflict, echo.Map{
			"message": "User with this email already exists",
		})
	}
	userID := pgtype.UUID{
		Bytes: uuid.New(),
		Valid: true,
	}
	createUserParams := sqlc.CreateUserParams{
		ID:                userID,
		Name:              req.Name,
		Email:             req.Email,
		PhoneNo:           req.PhoneNo,
		RegNo:             req.RegNo,
		Gender:            req.Gender,
		HostelBlock:       req.HostelBlock,
		RoomNo:            req.RoomNo,
		GithubProfile:     req.GithubProfile,
		Role:              req.Role,
		IsLeader:          false,
		IsVerified:        false,
		IsBanned:          false,
		IsProfileComplete: true,
	}

	if err := db.Queries.CreateUser(ctx, createUserParams); err != nil {
		fmt.Printf("%v\n", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{

			"message": "Failed to create user",
		})
	}
	return c.JSON(http.StatusCreated, echo.Map{
		"message": "User created successfully",
	})
}
*/
