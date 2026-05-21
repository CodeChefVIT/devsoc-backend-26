package controllers

import (
	"log"
	"net/http"
	"strings"
	"unicode"

	//"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/labstack/echo/v4"
)

func GetMe(c echo.Context) error {
	//ctx := c.Request().Context()

	user, ok := c.Get("user").(sqlc.User)
	if !ok {
		return c.JSON(http.StatusUnauthorized, models.Response{
			Success: false,
			Message: "Could not find user..",
		})
	}

	residency := ""
	if user.Residency != nil {
		residency = *user.Residency
	}
	resp := dto.UserData{
		ID:                user.ID,
		TeamID:            user.TeamID,
		Name:              user.Name,
		Email:             user.Email,
		RegNo:             user.RegNo,
		PhoneNo:           user.PhoneNo,
		Gender:            user.Gender,
		HostelBlock:       user.HostelBlock,
		RoomNo:            user.RoomNo,
		GithubProfile:     user.GithubProfile,
		Residency:         residency,
		ProfilePic:        user.GoogleProfilePic,
		Role:              user.Role,
		IsProfileComplete: user.IsProfileComplete,
		IsLeader:          user.IsLeader,
		IsBanned:          user.IsBanned,
	}

	return c.JSON(http.StatusOK, models.Response{
		Success: true,
		Message: "User fetched",
		Data:    resp,
	})

}

func CompleteProfile(c echo.Context) error {
	ctx := c.Request().Context()

	var req dto.CompleteProfileRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.Response{
			Success: false,
			Message: "Invalid request payload",
		})
	}
	user, ok := c.Get("user").(sqlc.User)
	if !ok {
		return c.JSON(http.StatusUnauthorized, models.Response{
			Success: false,
			Message: "User not found",
		})
	}

	if user.Name == nil || user.RegNo == nil || strings.TrimSpace(*user.RegNo) == "" {
		return c.JSON(http.StatusBadRequest, models.Response{
			Success: false,
			Message: "Name and registration number must be set via OAuth signup",
		})
	}
	namePtr := user.Name
	req.RegNo = *user.RegNo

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
		msgs := utils.FormatValidationErrors(err)
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Validation failed",
			Data:    msgs,
		})
	}

	if req.Residency == "hosteller" {
		if req.HostelBlock == "" || req.RoomNo == "" {
			return c.JSON(http.StatusBadRequest, models.Response{
				Success: false,
				Message: "Hostel block and room number required for hostellers",
			})
		}
	} else if req.Residency != "dayscholar" {
		return c.JSON(http.StatusBadRequest, models.Response{
			Success: false,
			Message: "Residency must be either hosteller or dayscholar",
		})
	}

	regNo := req.RegNo
	existing, err := db.Queries.GetUserByRegNo(ctx, &regNo)
	if err == nil && existing.ID != user.ID {
		return c.JSON(http.StatusConflict, models.Response{
			Success: false,
			Message: "Registration number already in use",
		})
	}

	if req.PhoneNo != "" {
		existingPhone, err := db.Queries.GetUserByPhoneNo(ctx, &req.PhoneNo)
		if err == nil && existingPhone.ID != user.ID {
			return c.JSON(http.StatusConflict, models.Response{
				Success: false,
				Message: "Phone number already in use",
			})
		}
	}

	phone := req.PhoneNo
	gender := req.Gender
	ghub := req.GithubProfile

	// Prepare optional hostel fields: only set when hosteller
	var hostel *string

	if req.Residency == "hosteller" {
		h := req.HostelBlock
		req.RoomNo = strings.TrimSpace(req.RoomNo)
		hostel = &h

	}
	err = db.Queries.CompleteUserProfile(ctx, sqlc.CompleteUserProfileParams{
		Email:         user.Email,
		Name:          namePtr,
		RegNo:         &req.RegNo,
		PhoneNo:       &phone,
		Gender:        &gender,
		Residency:     &req.Residency,
		HostelBlock:   hostel,
		RoomNo:        &req.RoomNo,
		GithubProfile: &ghub,
	})
	if err != nil {
		log.Println("Failed to complete user profile on db: ", err)
		return c.JSON(http.StatusInternalServerError, models.Response{
			Success: false,
			Message: "Failed to complete profile",
		})
	}

	return c.JSON(http.StatusOK, models.Response{
		Success: true,
		Message: "Profile completed successfully",
	})
}

func UpdateProfile(c echo.Context) error {
	ctx := c.Request().Context()

	var req dto.CompleteProfileRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid request payload",
		})
	}
	user, ok := c.Get("user").(sqlc.User)
	if !ok {
		return c.JSON(http.StatusUnauthorized, models.Response{
			Success: false,
			Message: "User not found",
		})
	}

	if user.Name == nil || user.RegNo == nil || strings.TrimSpace(*user.RegNo) == "" {
		return c.JSON(http.StatusBadRequest, models.Response{
			Success: false,
			Message: "Name and registration number must be set via OAuth signup",
		})
	}
	namePtr := user.Name
	req.RegNo = *user.RegNo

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
		msgs := utils.FormatValidationErrors(err)
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid request data",
			Data:    msgs,
		})
	}

	if req.Residency == "hosteller" {
		if req.HostelBlock == "" || req.RoomNo == "" {
			return c.JSON(http.StatusBadRequest, models.Response{
				Success: false,
				Message: "Hostel block and room number required for hostellers",
			})
		}
	} else if req.Residency != "dayscholar" {
		return c.JSON(http.StatusBadRequest, models.Response{
			Success: false,
			Message: "Residency must be either hosteller or dayscholar",
		})
	}

	regNo := req.RegNo
	existing, err := db.Queries.GetUserByRegNo(ctx, &regNo)
	if err == nil && existing.ID != user.ID {
		return c.JSON(http.StatusConflict, models.Response{
			Success: false,
			Message: "Registration number already in use",
		})
	}

	if req.PhoneNo != "" {
		existingPhone, err := db.Queries.GetUserByPhoneNo(ctx, &req.PhoneNo)
		if err == nil && existingPhone.ID != user.ID {
			return c.JSON(http.StatusConflict, models.Response{
				Success: false,
				Message: "Phone number already in use",
			})
		}
	}

	phone := req.PhoneNo
	gender := req.Gender
	ghub := req.GithubProfile

	var hostel *string

	if req.Residency == "hosteller" {
		h := req.HostelBlock
		req.RoomNo = strings.TrimSpace(req.RoomNo)
		hostel = &h

	}

	err = db.Queries.CompleteUserProfile(ctx, sqlc.CompleteUserProfileParams{
		Email:         user.Email,
		Name:          namePtr,
		RegNo:         &regNo,
		PhoneNo:       &phone,
		Gender:        &gender,
		Residency:     &req.Residency,
		HostelBlock:   hostel,
		RoomNo:        &req.RoomNo,
		GithubProfile: &ghub,
	})
	if err != nil {

		log.Println("Failed to update user profile on db: ", "email:", user.Email, "Error: ", err)

		if strings.Contains(err.Error(), "users_phone_no_key") {
			return c.JSON(http.StatusConflict, models.Response{
				Success: false,
				Message: "Phone number already in use",
			})
		}
		return c.JSON(http.StatusInternalServerError, models.Response{
			Success: false,
			Message: "Failed to edit profile",
		})

	}

	return c.JSON(http.StatusOK, models.Response{
		Success: true,
		Message: "Profile edited successfully",
	})
}
