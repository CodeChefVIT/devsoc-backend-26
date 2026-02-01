package controllers

import (
	"net/http"
	"strings"
	"unicode"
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
		"residency":           user.Residency,
		"profile_pic":         user.GithubProfile,
		"role":                user.Role,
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

	req.RegNo = strings.ToUpper(strings.TrimSpace(req.RegNo))
	req.Gender = strings.ToUpper(strings.TrimSpace(req.Gender))
	req.Residency = strings.ToLower(strings.TrimSpace(req.Residency))
	req.HostelBlock = strings.ToUpper(strings.TrimSpace(req.HostelBlock))

	
	req.PhoneNo = strings.TrimSpace(req.PhoneNo)
	req.PhoneNo = strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, req.PhoneNo)

	if err := utils.Validate.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"message": "Invalid request data"})
	}

	if req.Residency == "hosteller" {
		if req.HostelBlock == "" || req.RoomNo <= 0 {
			return c.JSON(http.StatusBadRequest, echo.Map{"message": "Hostel block and room number required for hostellers"})
		}
	} else if req.Residency != "dayscholar" {
		return c.JSON(http.StatusBadRequest, echo.Map{"message": "residency must be one of hosteller or dayscholar"})
	}

	user, ok := c.Get("user").(sqlc.User)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "User not found"})
	}

	regNo := req.RegNo
	existing, err := db.Queries.GetUserByRegNo(ctx, &regNo)
	if err == nil && existing.ID != user.ID {
		return c.JSON(http.StatusConflict, echo.Map{"message": "Registration number already in use"})
	}

	phone := req.PhoneNo
	gender := req.Gender
	ghub := req.GithubProfile

	// Prepare optional hostel fields: only set when hosteller
	var hostel *string
	var room *int32
	if req.Residency == "hosteller" {
		h := req.HostelBlock
		r := int32(req.RoomNo)
		hostel = &h
		room = &r
	}

	namePtr := user.Name
	err = db.Queries.CompleteUserProfile(ctx, sqlc.CompleteUserProfileParams{
		Email:       user.Email,
		Name:        namePtr,
		RegNo:       &regNo,
		PhoneNo:     &phone,
		Gender:      &gender,
		Residency:   &req.Residency,
		HostelBlock: hostel,
		RoomNo:      room,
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

	req.RegNo = strings.ToUpper(strings.TrimSpace(req.RegNo))
	req.Gender = strings.ToUpper(strings.TrimSpace(req.Gender))
	// normalize residency and hostel block
	req.Residency = strings.ToLower(strings.TrimSpace(req.Residency))
	req.HostelBlock = strings.ToUpper(strings.TrimSpace(req.HostelBlock))

	req.PhoneNo = strings.TrimSpace(req.PhoneNo)
	req.PhoneNo = strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, req.PhoneNo)

	if err := utils.Validate.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"message": "Invalid request data"})
	}

	// Conditional validation: hostel fields required only for hostellers
	if req.Residency == "hosteller" {
		if req.HostelBlock == "" || req.RoomNo <= 0 {
			return c.JSON(http.StatusBadRequest, echo.Map{"message": "Hostel block and room number required for hostellers"})
		}
	} else if req.Residency != "dayscholar" {
		return c.JSON(http.StatusBadRequest, echo.Map{"message": "residency must be one of hosteller or dayscholar"})
	}

	user, ok := c.Get("user").(sqlc.User)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "User not found"})
	}

	regNo := req.RegNo
	existing, err := db.Queries.GetUserByRegNo(ctx, &regNo)
	if err == nil && existing.ID != user.ID {
		return c.JSON(http.StatusConflict, echo.Map{"message": "Registration number already in use"})
	}

	phone := req.PhoneNo
	gender := req.Gender
	ghub := req.GithubProfile

	// Prepare optional hostel fields: only set when hosteller
	var hostel *string
	var room *int32
	if req.Residency == "hosteller" {
		h := req.HostelBlock
		r := int32(req.RoomNo)
		hostel = &h
		room = &r
	}

	namePtr := user.Name
	err = db.Queries.CompleteUserProfile(ctx, sqlc.CompleteUserProfileParams{
		Email:       user.Email,
		Name:        namePtr,
		RegNo:       &regNo,
		PhoneNo:     &phone,
		Gender:      &gender,
		Residency:   &req.Residency,
		HostelBlock: hostel,
		RoomNo:      room,
		GithubProfile: &ghub,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"message": "Failed to edit profile"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Profile edited successfully"})
}