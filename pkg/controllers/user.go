package controllers

import (
	"net/http"
	"strings"
	//"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/labstack/echo/v4"
)


func GetMe(c echo.Context) error {
	//ctx := c.Request().Context()

	user, ok := c.Get("user").(sqlc.User)
	if !ok {
		return c.JSON(http.StatusInternalServerError, echo.Map{"message": "Failed to fetch user"})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"id":                  user.ID,
		"team_id":             user.TeamID,
		"name":                user.Name,
		"email":               user.Email,
		"reg_no":              user.RegNo,
		"phone_no":            user.PhoneNo,
		"gender":              user.Gender,
		"hostel_block":        user.HostelBlock,
		"room_no":             user.RoomNo,
		"github_profile":      user.GithubProfile,
		"role":                user.Role,
		"is_verified":         user.IsVerified,
		"is_profile_complete": user.IsProfileComplete,
		"is_leader":           user.IsLeader,
		"is_banned":           user.IsBanned,
	})
}

func CompleteProfile(c echo.Context) error {
	ctx := c.Request().Context()

	var req dto.CompleteProfileRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"message": "Invalid request payload"})
	}

	req.Name = strings.TrimSpace(req.Name)
	req.RegNo = strings.ToUpper(strings.TrimSpace(req.RegNo))
	req.Gender = strings.ToUpper(strings.TrimSpace(req.Gender))
	req.HostelBlock = strings.ToUpper(strings.TrimSpace(req.HostelBlock))

	if err := utils.Validate.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"message": "Invalid request data"})
	}

	user, ok := c.Get("user").(sqlc.User)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "User not found"})
	}

	if !user.IsVerified {
		return c.JSON(http.StatusUnauthorized, echo.Map{"message": "User not verified"})
	}

	if user.IsProfileComplete {
		return c.JSON(http.StatusBadRequest, echo.Map{"message": "Profile already completed"})
	}

	regNo := req.RegNo
	existing, err := db.Queries.GetUserByRegNo(ctx, &regNo)
	if err == nil && existing.ID != user.ID {
		return c.JSON(http.StatusConflict, echo.Map{"message": "Registration number already in use"})
	}

	name := req.Name
	phone := req.PhoneNo
	gender := req.Gender
	hostel := req.HostelBlock
	room := int32(req.RoomNo)
    ghub := req.GithubProfile

	err = db.Queries.CompleteUserProfile(ctx, sqlc.CompleteUserProfileParams{
		Email:       user.Email,
		Name:        &name,
		RegNo:       &regNo,
		PhoneNo:     &phone,
		Gender:      &gender,
		HostelBlock: &hostel,
		RoomNo:      &room,
		GithubProfile: &ghub,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"message": "Failed to complete profile"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Profile completed successfully"})
}

func UpdateProfile(c echo.Context) error {
	ctx := c.Request().Context()

	var req dto.CompleteProfileRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"message": "Invalid request payload"})
	}

	req.Name = strings.TrimSpace(req.Name)
	req.RegNo = strings.ToUpper(strings.TrimSpace(req.RegNo))
	req.Gender = strings.ToUpper(strings.TrimSpace(req.Gender))
	req.HostelBlock = strings.ToUpper(strings.TrimSpace(req.HostelBlock))

	if err := utils.Validate.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"message": "Invalid request data"})
	}

	user, ok := c.Get("user").(sqlc.User)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "User not found"})
	}
	if !user.IsVerified{
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "User not verified"})
	}

	regNo := req.RegNo
	existing, err := db.Queries.GetUserByRegNo(ctx, &regNo)
	if err == nil && existing.ID != user.ID {
		return c.JSON(http.StatusConflict, echo.Map{"message": "Registration number already in use"})
	}

	name := req.Name
	phone := req.PhoneNo
	gender := req.Gender
	hostel := req.HostelBlock
	room := int32(req.RoomNo)
	ghub := req.GithubProfile

	err = db.Queries.CompleteUserProfile(ctx, sqlc.CompleteUserProfileParams{
		Email:       user.Email,
		Name:        &name,
		RegNo:       &regNo,
		PhoneNo:     &phone,
		Gender:      &gender,
		HostelBlock: &hostel,
		RoomNo:      &room,
		GithubProfile: &ghub,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"message": "Failed to edit profile"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Profile edited successfully"})
}