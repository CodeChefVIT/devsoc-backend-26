package seeder

import (
	"math/rand"
	"net/http"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
)

var hostelBlocks = []string{"A", "B", "C", "D"}
var genders = []string{"M", "F"}

func SeedUsers(c echo.Context) error {

	if os.Getenv("ENV") == "production" {
		return c.JSON(http.StatusForbidden, echo.Map{
			"error": "Seeder disabled in production",
		})
	}

	for i := 0; i < 10; i++ {

		userID := uuid.New()

		name := "User " + userID.String()[:8]
		email := "user_" + userID.String()[:8] + "@vitstudent.ac.in"
		phone := randomPhone()
		regNo := "23BCE" + randomDigits(4)

        
		teamId, _ := utils.GenerateTeamCode(6)
		teamUUID, err := uuid.Parse(teamId)
		if err != nil {
			return err
		}

		// 1) Create user with email + pass hash
		err = db.Queries.CreateUser(c.Request().Context(), sqlc.CreateUserParams{
			ID:               toPgUUID(userID),
			Email:            email,
			GoogleID:         nil,
			GoogleProfilePic: nil,
		})
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{
				"error": err.Error(),
			})
		}

		// 2) Assign team
		err = db.Queries.UpdateTeamByEmail(c.Request().Context(), sqlc.UpdateTeamByEmailParams{
			TeamID: toPgUUID(teamUUID),
			Email:  email,
		})
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{
				"error": err.Error(),
			})
		}

		// 3) Complete profile
		err = db.Queries.CompleteUserProfile(c.Request().Context(), sqlc.CompleteUserProfileParams{
			Email:       email,
			Name:        &name,
			RegNo:       &regNo,
			PhoneNo:     &phone,
			Gender:      &genders[rand.Intn(len(genders))],
			HostelBlock: &hostelBlocks[rand.Intn(len(hostelBlocks))],
			//RoomNo:      int32Ptr(int32(rand.Intn(500) + 1)),
		})
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{
				"error": err.Error(),
			})
		}
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "10 users seeded successfully",
	})
}

func toPgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{
		Bytes: u,
		Valid: true,
	}
}

func int32Ptr(i int32) *int32 {
	return &i
}

func randomDigits(n int) string {
	digits := "0123456789"
	res := ""
	for i := 0; i < n; i++ {
		res += string(digits[rand.Intn(10)])
	}
	return res
}

func randomPhone() string {
	return "9" + randomDigits(9)
}
