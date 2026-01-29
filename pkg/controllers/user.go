package controllers

import (
	"net/http"
	"strings"
	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/labstack/echo/v4"
)

func JoinTeam(c echo.Context) error {
	ctx := c.Request().Context()

	email, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{"message": "Unauthorized"})
	}

	var req dto.JoinTeamRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid request"})
	}

	userKey := email
	teamKey, err := db.Queries.GetTeamIDByCode(ctx, req.TeamCode)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "team not found"})
	}

	teamKeyst := teamKey.String()

	ok, err = redis.RequestManager.SetNX(ctx, userKey, teamKeyst, 30*time.Minute).Result()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to process request"})
	}
	if !ok {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "you already have a pending join request"})
	}

	if err := redis.RequestManager.SAdd(ctx, teamKeyst, email).Err(); err != nil {
		redis.RequestManager.Del(ctx, userKey)
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to join team"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "join request sent"})
}

func CancelRequest(c echo.Context) error {
	ctx := c.Request().Context()

	email, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{"message": "Unauthorized"})
	}

	userKey := email
	teamCode, err := redis.RequestManager.Get(ctx, userKey).Result()
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "no pending join request found"})
	}

	teamKey := teamCode

	if err := redis.RequestManager.Del(ctx, userKey).Err(); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to cancel request"})
	}

	if err := redis.RequestManager.SRem(ctx, teamKey, email).Err(); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to cancel request"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "join request cancelled"})
}

func GetRequests(c echo.Context) error {
	ctx := c.Request().Context()

	email, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{"message": "Unauthorized"})
	}

	teamID, err := db.Queries.GetTeamIDByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"message": "User or team not found"})
	}

	requests, err := redis.RequestManager.SMembers(ctx, teamID.String()).Result()
	if err != nil || len(requests) == 0 {
		return c.JSON(http.StatusOK, echo.Map{"requests": []string{}})
	}

	return c.JSON(http.StatusOK, echo.Map{"requests": requests})
}

func AcceptRequest(c echo.Context) error {
	ctx := c.Request().Context()

	me, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{"message": "Unauthorized"})
	}

	var req dto.AcceptRequest
	if err := c.Bind(&req); err != nil || req.Email == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid request"})
	}

	teamID, err := db.Queries.GetTeamIDByEmail(ctx, me)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to verify team"})
	}

	teamKey := teamID.String()
	userKey := req.Email

	isMember, err := redis.RequestManager.SIsMember(ctx, teamKey, userKey).Result()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Internal error"})
	}
	if !isMember {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "no pending request from user"})
	}

	exists, err := db.Queries.UserExistsByEmail(ctx, req.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "internal server error"})
	}
	if !exists {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "user not found"})
	}

	userTeamID, err := db.Queries.GetTeamIDByEmail(ctx, req.Email)
	if err == nil && userTeamID.Valid {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "user already in a team"})
	}

	teamSize, err := db.Queries.GetTeamSizeByID(ctx, teamID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to get team size"})
	}
	if teamSize >= 5 {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "team is full"})
	}

	err = db.Queries.UpdateTeamByEmail(ctx, sqlc.UpdateTeamByEmailParams{
		TeamID: teamID,
		Email:  req.Email,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to add user to team"})
	}

	err = db.Queries.IncrementTeamSize(ctx, teamID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to update team size"})
	}

	redis.RequestManager.SRem(ctx, teamKey, userKey)
	redis.RequestManager.Del(ctx, userKey)

	return c.JSON(http.StatusOK, echo.Map{"message": "user added to team successfully"})
}

func GetMe(c echo.Context) error {
	ctx := c.Request().Context()

	me, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{"message": "Unauthorized"})
	}

	user, err := db.Queries.GetUserByEmail(ctx, me)
	if err != nil {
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

	me, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{"message": "Unauthorized"})
	}

	user, err := db.Queries.GetUserByEmail(ctx, me)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"message": "Failed to fetch user"})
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

	err = db.Queries.CompleteUserProfile(ctx, sqlc.CompleteUserProfileParams{
		Email:       user.Email,
		Name:        &name,
		RegNo:       &regNo,
		PhoneNo:     &phone,
		Gender:      &gender,
		HostelBlock: &hostel,
		RoomNo:      &room,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"message": "Failed to complete profile"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Profile completed successfully"})
}
