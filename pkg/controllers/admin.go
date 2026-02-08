package controllers

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	rds "github.com/CodeChefVIT/devsoc-backend-26/pkg/redis"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

func GetIdeasByTrack(c echo.Context) error {
	ctx := c.Request().Context()
	search := c.QueryParam("search")
	limit, cursorID, err := utils.ParseLimitAndCursor(c, 10)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}
	ideas, err := db.Queries.GetIdeasByTrack(ctx, sqlc.GetIdeasByTrackParams{
		Column1: search,
		Column2: cursorID,
		Column3: int32(limit),
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}
	nextCursor := utils.GetNextCursor(ideas)
	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "ideas fetched successfully",
		Data: map[string]interface{}{
			"ideas":       ideas,
			"next_cursor": nextCursor, // just to check cursor pagination
		},
	})
}

func GetAllIdeas(c echo.Context) error {
	ctx := c.Request().Context()
	limit, cursor, e := utils.ParseLimitAndCursor(c, 10)
	if e != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: e.Error(),
		})
	}
	idea, err := db.Queries.GetAllIdeas(ctx, sqlc.GetAllIdeasParams{
		Column1: cursor,
		Limit:   limit,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}
	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Data:    idea,
	})
}

func GetLeaderBoard(c echo.Context) error {
	ctx := c.Request().Context()

	name := c.QueryParam("name")
	limit, cursor, err := utils.ParseLimitAndCursor(c, 10)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}

	var cursorTotal *int64
	if ct := c.QueryParam("cursor_total"); ct != "" {
		if v, err := strconv.ParseInt(ct, 10, 64); err == nil {
			cursorTotal = &v
		}
	}

	if !cursor.Valid {
		cursor = pgtype.UUID{Valid: false}
	}

	var nameParam *string
	if name != "" {
		nameParam = &name
	}

	rows, err := db.Queries.GetLeaderboard(ctx, sqlc.GetLeaderboardParams{
		Limit:        limit,
		CursorTeamID: cursor,
		CursorTotal:  cursorTotal,
		Name:         nameParam,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "failed to fetch leaderboard",
			Data: map[string]string{
				"error": err.Error(),
			},
		})
	}

	leaderboard := []models.TeamLeaderboard{}
	teamIndex := make(map[string]int)

	var nextCursorTeam pgtype.UUID
	var nextCursorTotal int64

	for _, row := range rows {
		teamID := row.TeamID.String()
		idx, exists := teamIndex[teamID]

		if !exists {
			leaderboard = append(leaderboard, models.TeamLeaderboard{
				TeamCode:     row.Code,
				TeamName:     row.TeamName,
				Rounds:       []models.Round{},
				OverallTotal: int(row.OverallTotal),
			})
			idx = len(leaderboard) - 1
			teamIndex[teamID] = idx
		}

		leaderboard[idx].Rounds = append(leaderboard[idx].Rounds, models.Round{
			Round:          int(row.Round),
			Design:         int(row.Design),
			Implementation: int(row.Implementation),
			Presentation:   int(row.Presentation),
			RoundTotal:     int(row.RoundTotal),
		})

		nextCursorTeam = row.TeamID
		nextCursorTotal = row.OverallTotal
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Leaderboard fetched successfully",
		Data: map[string]interface{}{
			"leaderboard": leaderboard,
			"next_cursor": map[string]interface{}{
				"team_id":     nextCursorTeam,
				"total_score": nextCursorTotal,
			},
		},
	})
}

func UploadPanelsCSV(c echo.Context) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "file not provided",
		})
	}

	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "failed to open file",
			Data:    map[string]string{"error": err.Error()},
		})
	}
	defer src.Close()

	reader := csv.NewReader(src)
	rows, err := utils.ValidatePanelCSV(reader)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: err.Error(),
			Data:    map[string]string{"error": err.Error()},
		})
	}
	for i, row := range rows {
		if i == 0 {
			continue
		}
		panelNo, members, err := utils.ValidatePanelRow(i, row)
		if err != nil {
			return c.JSON(http.StatusBadRequest, &models.Response{
				Success: false,
				Message: err.Error(),
				Data:    map[string]interface{}{"row_index": i, "row": row},
			})
		}
		lockKey := "panel_lock:" + strconv.Itoa(panelNo)

		if err := rds.AcquireLock(lockKey, 20*time.Second); err != nil {
			return c.JSON(http.StatusConflict, &models.Response{
				Success: false,
				Message: "Panel " + strconv.Itoa(panelNo) + " is being modified by another admin",
			})
		}
		var upsertErr error
		func() {
			defer rds.ReleaseLock(lockKey)
			panel := models.Panel{Members: members}
			panelJSON, err := json.Marshal(panel)
			if err != nil {
				upsertErr = err
				return
			}

			upsertErr = db.Queries.UpsertPanel(c.Request().Context(), sqlc.UpsertPanelParams{
				PanelNo:   int32(panelNo),
				PanelJson: panelJSON,
			})
		}()
		if upsertErr != nil {
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Success: false,
				Message: "failed to upsert panel",
				Data:    map[string]string{"error": upsertErr.Error()},
			})
		}
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Panels uploaded successfully",
	})
}

func GetPanels(c echo.Context) error {
	panels, err := db.Queries.GetAllPanels(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "failed to fetch panels",
			Data:    map[string]string{"error": err.Error()},
		})
	}

	var res []map[string]interface{}
	for _, p := range panels {
		var panel models.Panel
		if err := json.Unmarshal(p.PanelJson, &panel); err != nil {
			res = append(res, map[string]interface{}{
				"panel_no":   p.PanelNo,
				"panel_json": nil,
				"error":      "invalid panel_json",
			})
			continue
		}
		res = append(res, map[string]interface{}{
			"panel_no":   p.PanelNo,
			"panel_json": panel,
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Data:    res,
	})
}

func DeletePanel(c echo.Context) error {
	no, err := strconv.Atoi(c.Param("panel_no"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "invalid panel number",
			Data:    map[string]interface{}{"value": c.Param("panel_no")},
		})
	}
	lockKey := "panel_lock:" + strconv.Itoa(no)

	if err := rds.AcquireLock(lockKey, 20*time.Second); err != nil {
		return c.JSON(http.StatusConflict, &models.Response{
			Success: false,
			Message: "Panel is being modified by another admin. Please try again after 20 seconds.",
		})
	}
	defer rds.ReleaseLock(lockKey)

	rows, err := db.Queries.DeletePanel(c.Request().Context(), int32(no))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "failed to delete panel",
			Data:    map[string]string{"error": err.Error()},
		})
	}

	if rows == 0 {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "panel not found",
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "panel deleted",
	})
}

func AddPanelMember(c echo.Context) error {
	var req struct {
		PanelNo int      `json:"panel_no"`
		Name    string   `json:"name"`
		Domains []string `json:"domains"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "invalid payload",
			Data:    map[string]string{"error": err.Error()},
		})
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.PanelNo <= 0 || req.Name == "" {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "panel_no must be > 0 and name must be non-empty",
		})
	}

	dd := make([]string, 0, len(req.Domains))
	seen := make(map[string]struct{})
	for _, d := range req.Domains {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		if _, ok := seen[d]; !ok {
			seen[d] = struct{}{}
			dd = append(dd, d)
		}
	}
	if len(dd) == 0 {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "domains cannot be empty",
		})
	}
	req.Domains = dd
	lockKey := "panel_lock:" + strconv.Itoa(req.PanelNo)

	if err := rds.AcquireLock(lockKey, 20*time.Second); err != nil {
		return c.JSON(http.StatusConflict, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}
	defer rds.ReleaseLock(lockKey)

	panelJSON, err := db.Queries.GetPanelByNo(c.Request().Context(), int32(req.PanelNo))
	if err != nil {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "panel not found",
			Data:    map[string]string{"error": err.Error()},
		})
	}

	var panel models.Panel
	if err := json.Unmarshal(panelJSON, &panel); err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "corrupted panel json",
			Data:    map[string]string{"error": err.Error()},
		})
	}
	for _, m := range panel.Members {
		if m.Name == req.Name {
			return c.JSON(http.StatusConflict, &models.Response{
				Success: false,
				Message: "member already exists",
			})
		}
	}
	panel.Members = append(panel.Members, models.PanelMember{
		Name:    req.Name,
		Domains: req.Domains,
	})

	newJSON, err := json.Marshal(panel)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "failed to encode updated panel",
			Data:    map[string]string{"error": err.Error()},
		})
	}

	if err := db.Queries.UpdatePanelJSON(c.Request().Context(), sqlc.UpdatePanelJSONParams{
		PanelNo:   int32(req.PanelNo),
		PanelJson: newJSON,
	}); err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "failed to persist panel update",
			Data:    map[string]string{"error": err.Error()},
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Panel member added",
	})
}

func DeletePanelMember(c echo.Context) error {
	var req struct {
		PanelNo int    `json:"panel_no"`
		Name    string `json:"name"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "invalid payload",
			Data:    map[string]string{"error": err.Error()},
		})
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.PanelNo <= 0 || req.Name == "" {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "panel_no must be > 0 and name must be non-empty",
		})
	}
	lockKey := "panel_lock:" + strconv.Itoa(req.PanelNo)

	if err := rds.AcquireLock(lockKey, 20*time.Second); err != nil {
		return c.JSON(http.StatusConflict, &models.Response{
			Success: false,
			Message: "Panel is being modified by another admin. Please try again after 20 seconds.",
		})
	}
	defer rds.ReleaseLock(lockKey)

	panelJSON, err := db.Queries.GetPanelByNo(c.Request().Context(), int32(req.PanelNo))
	if err != nil {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "panel not found",
			Data:    map[string]string{"error": err.Error()},
		})
	}

	var panel models.Panel
	if err := json.Unmarshal(panelJSON, &panel); err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "corrupted panel json",
			Data:    map[string]string{"error": err.Error()},
		})
	}
	newMembers := make([]models.PanelMember, 0, len(panel.Members))
	found := false
	for _, m := range panel.Members {
		if m.Name == req.Name {
			found = true
			continue
		}
		newMembers = append(newMembers, m)
	}

	if !found {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "member not found in panel",
			Data:    map[string]interface{}{"panel_no": req.PanelNo, "name": req.Name},
		})
	}

	panel.Members = newMembers
	newJSON, err := json.Marshal(panel)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "failed to encode updated panel",
			Data:    map[string]string{"error": err.Error()},
		})
	}

	if err := db.Queries.UpdatePanelJSON(c.Request().Context(), sqlc.UpdatePanelJSONParams{
		PanelNo:   int32(req.PanelNo),
		PanelJson: newJSON,
	}); err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "failed to persist panel update",
			Data:    map[string]string{"error": err.Error()},
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Panel member deleted",
	})
}

func GetAllUsers(ec echo.Context) error {
	ctx := ec.Request().Context()
	limitParam := ec.QueryParam("limit")
	cursor := ec.QueryParam("cursor")
	name := ec.QueryParam("name")
	gender := ec.QueryParam("gender")

	limit := 20
	if limitParam != "" {
		lt, err := strconv.Atoi(limitParam)
		if err != nil || lt <= 0 {
			return ec.JSON(http.StatusBadRequest, &models.Response{
				Success: false,
				Message: "limit must be a valid positive integer",
			})
		}
		limit = lt
	}

	var nameText pgtype.Text
	if name == "" {
		nameText = pgtype.Text{Valid: false}
	} else {
		nameText = pgtype.Text{String: name, Valid: true}
	}

	var genderText pgtype.Text
	if gender == "" {
		genderText = pgtype.Text{Valid: false}
	} else {
		genderText = pgtype.Text{String: gender, Valid: true}
	}

	var cursorUUID pgtype.UUID
	if cursor == "" {
		cursorUUID = pgtype.UUID{Valid: false}
	} else {
		if err := cursorUUID.Scan(cursor); err != nil {
			return ec.JSON(http.StatusBadRequest, &models.Response{
				Success: false,
				Message: "Invalid UUID for cursor",
			})
		}
	}

	users, err := db.Queries.GetAllUsers(ctx, sqlc.GetAllUsersParams{
		Column1: nameText,
		Column2: cursorUUID,
		Limit:   int32(limit + 1),
		Column4: genderText,
	})
	if err != nil {
		return ec.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}

	var nextCursorStr string
	if len(users) > int(limit) {
		nextCursor := users[len(users)-1].ID
		nextCursorStr = nextCursor.String()
		users = users[:limit]
	} else {
		nextCursorStr = ""
	}

	return ec.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Users fetched successfully",
		Data: map[string]interface{}{
			"users":       users,
			"next_cursor": nextCursorStr,
		},
	})
}

func GetUserByEmail(ec echo.Context) error {
	email := ec.Param("email")
	ctx := ec.Request().Context()
	user, err := db.Queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ec.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		}
		return ec.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}

	return ec.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "User fetched",
		Data: map[string]interface{}{
			"user": user,
		},
	})
}

func GetUsersByGender(ec echo.Context) error {
	gender := ec.Param("gender")
	ctx := ec.Request().Context()
	if gender != "M" && gender != "F" && gender != "O" {
		return ec.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Gender should be M ,F or O",
		})
	}

	users, err := db.Queries.GetUsersByGender(ctx, &gender)
	if err != nil {
		return ec.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}

	return ec.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Users fetched successfully",
		Data: map[string]interface{}{
			"users": users,
		},
	})
}

func GetTeamAdmin(c echo.Context) error {
	ctx := c.Request().Context()
	teamIDStr := c.Param("id")

	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid team ID format",
		})
	}

	team, err := db.Queries.GetTeamById(ctx, pgtype.UUID{Bytes: teamID, Valid: true})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: "Team not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to fetch team",
		})
	}
	teampgUUID := pgtype.UUID{
		Bytes: teamID,
		Valid: true,
	}

	teamMembers, err := db.Queries.GetUsersByTeamId(ctx, teampgUUID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to fetch team members",
		})
	}
	idea, err := db.Queries.GetIdeaByTeamID(ctx, pgtype.UUID{Bytes: teamID, Valid: true})
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, pgx.ErrNoRows) {
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Success: false,
				Message: "Failed to fetch idea",
			})
		}
		idea = sqlc.GetIdeaByTeamIDRow{}
	}

	scores, err := db.Queries.GetScoresByTeam(ctx, pgtype.UUID{Bytes: teamID, Valid: true})
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, pgx.ErrNoRows) {
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Success: false,
				Message: "Failed to fetch scores",
			})
		}
		scores = []sqlc.Score{}
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Team fetched successfully",
		Data: map[string]interface{}{
			"team":         team,
			"team_members": teamMembers,
			"idea":         idea,
			"scores":       scores,
		},
	})
}

func GetTeamLeaderByID(c echo.Context) error {
	ctx := c.Request().Context()

	teamIDStr := c.Param("id")
	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid team ID format",
		})
	}

	teampgUUID := pgtype.UUID{
		Bytes: teamID,
		Valid: true,
	}

	users, err := db.Queries.GetUsersByTeamId(ctx, teampgUUID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to fetch team members",
		})
	}

	var leaderUser sqlc.User
	leaderFound := false
	for _, member := range users {
		user, err := db.Queries.GetUserByEmail(ctx, member.Email)
		if err == nil && user.IsLeader {
			leaderUser = user
			leaderFound = true
			break
		}
	}

	if !leaderFound {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "Team leader not found",
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Team leader fetched successfully",
		Data: map[string]interface{}{
			"user": leaderUser,
		},
	})
}

func GetTeamsByTrack(c echo.Context) error {
	trackParam := c.Param("track")

	teams, err := db.Queries.GetTeamByTrack(c.Request().Context(), trackParam)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Teams fetched successfully by track",
		Data: map[string]interface{}{
			"teams": teams,
		},
	})
}

func BanUser(c echo.Context) error {
	var payload dto.BanUserRequest

	if err := c.Bind(&payload); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}

	if err := utils.Validate.Struct(payload); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Data:    utils.FormatValidationErrors(err),
		})
	}

	ctx := c.Request().Context()

	_, err := db.Queries.GetUserByEmail(ctx, payload.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: "User does not exist",
			})
		}
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}
	err = db.Queries.BanUser(ctx, payload.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "User banned successfully",
		Data:    map[string]interface{}{},
	})
}

func UnbanUser(c echo.Context) error {
	var payload dto.UnbanUserRequest

	if err := c.Bind(&payload); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}

	if err := utils.Validate.Struct(payload); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Data:    utils.FormatValidationErrors(err),
		})
	}

	ctx := c.Request().Context()

	_, err := db.Queries.GetUserByEmail(ctx, payload.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: "User does not exist",
			})
		}
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}

	err = db.Queries.UnbanUser(ctx, payload.Email)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "User unbanned successfully",
		Data:    map[string]interface{}{},
	})
}

func GetSubmissionByTeam(c echo.Context) error {
	ctx := c.Request().Context()
	// based on uuid
	teamIDStr := c.Param("team_id")

	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid team ID format",
		})
	}

	submission, err := db.Queries.GetSubmissionByTeamID(ctx, pgtype.UUID{Bytes: teamID, Valid: true})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: "Submission not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to fetch submission",
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Data:    submission,
	})
}

func GetAllSubmissions(c echo.Context) error {
	ctx := c.Request().Context()

	submissions, err := db.Queries.GetAllSubmissions(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to fetch submissions",
		})
	}

	return c.JSON(http.StatusOK, submissions)
}

func DownloadTeamsCSV(c echo.Context) error {
	ctx := c.Request().Context()

	teams, err := db.Queries.GetAllTeams(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "failed to fetch teams",
			Data:    map[string]string{"error": err.Error()},
		})
	}

	csvData, err := generateTeamsCSV(ctx, teams)
	if err != nil {
		var rowErr *csvRowError
		if errors.As(err, &rowErr) {
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Success: false,
				Message: rowErr.message,
				Data:    map[string]interface{}{"team_id": rowErr.teamID, "error": rowErr.err.Error()},
			})
		}
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "failed to generate CSV",
			Data:    map[string]string{"error": err.Error()},
		})
	}

	filename := fmt.Sprintf("hackathon-teams-%s.csv", time.Now().Format("2006-01-02-150405"))
	c.Response().Header().Set("Content-Type", "text/csv; charset=utf-8")
	c.Response().Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Response().Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")

	return c.Blob(http.StatusOK, "text/csv", csvData)
}

func IncrementTeamRound(c echo.Context) error {
	ctx := c.Request().Context()

	var req dto.IncrementTeamRound

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "invalid request body",
			Data:    map[string]string{"error": err.Error()},
		})
	}
	if len(req.TeamIDs) == 0 {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "team_ids cannot be empty",
		})
	}

	teamUUIDs := make([]pgtype.UUID, len(req.TeamIDs))
	for i, teamIDStr := range req.TeamIDs {
		teamID, err := uuid.Parse(teamIDStr)
		if err != nil {
			return c.JSON(http.StatusBadRequest, &models.Response{
				Success: false,
				Message: "invalid team ID format",
				Data:    map[string]string{"team_id": teamIDStr},
			})
		}
		teamUUIDs[i] = pgtype.UUID{Bytes: teamID, Valid: true}
	}

	for _, teamUUID := range teamUUIDs {
		if err := db.Queries.UpdateRoundQualified(ctx, teamUUID); err != nil {
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Success: false,
				Message: "failed to update teams",
				Data:    map[string]string{"error": err.Error()},
			})
		}

		if err := db.Queries.SetIsSelectedByTeamID(ctx, sqlc.SetIsSelectedByTeamIDParams{
			TeamID:     teamUUID,
			IsSelected: true,
		}); err != nil {
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Success: false,
				Message: "failed to update team selection status",
				Data:    map[string]string{"team_id": teamUUID.String(), "error": err.Error()},
			})
		}
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "round qualified updated successfully",
		Data: map[string]interface{}{
			"count": len(req.TeamIDs),
		},
	})

}

// generateTeamsCSV builds CSV bytes for all teams (headers + one row per team).
func generateTeamsCSV(ctx context.Context, teams []sqlc.Team) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	defer w.Flush()

	// for excel
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	headers := []string{
		"Team ID", "Team Name", "Team Code", "Team Size", "Round Qualified",
		"Is Banned", "Total Score", "Member Count", "Members",
		"Idea Title", "Idea Track", "Idea Description",
	}
	if err := w.Write(headers); err != nil {
		return nil, fmt.Errorf("failed to write CSV headers: %w", err)
	}

	for _, team := range teams {
		row, err := buildTeamCSVRow(ctx, team)
		if err != nil {
			return nil, err
		}
		if err := w.Write(row); err != nil {
			return nil, fmt.Errorf("failed to write CSV row: %w", err)
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("failed to flush CSV writer: %w", err)
	}

	return buf.Bytes(), nil
}

func buildTeamCSVRow(ctx context.Context, team sqlc.Team) ([]string, error) {
	teamID := uuid.UUID(team.ID.Bytes).String()

	members, err := db.Queries.GetUsersByTeamId(ctx, team.ID)
	if err != nil {
		return nil, &csvRowError{
			teamID:  teamID,
			err:     err,
			message: "failed to fetch team members",
		}
	}
	idea, err := fetchTeamIdea(ctx, team.ID, teamID)
	if err != nil {
		return nil, err
	}

	return []string{
		teamID,
		sanitizeCSVField(team.Name),
		sanitizeCSVField(team.Code),
		strconv.Itoa(int(team.TeamSize)),
		formatRoundQualified(team.RoundQualified),
		strconv.FormatBool(team.IsBanned),
		strconv.Itoa(int(team.TotalScore)),
		strconv.Itoa(len(members)),
		formatMembers(members),
		sanitizeCSVField(idea.Title),
		sanitizeCSVField(idea.Track),
		sanitizeCSVField(idea.Description),
	}, nil
}

func fetchTeamIdea(ctx context.Context, teamID pgtype.UUID, teamIDStr string) (teamIdea, error) {
	idea, err := db.Queries.GetIdeaByTeamID(ctx, teamID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return teamIdea{}, nil // No idea submitted yet
		}
		return teamIdea{}, &csvRowError{
			teamID:  teamIDStr,
			err:     err,
			message: "failed to fetch idea",
		}
	}

	return teamIdea{
		Title:       idea.Title,
		Track:       idea.Track,
		Description: idea.Description,
	}, nil
}

func formatMembers(members []sqlc.GetUsersByTeamIdRow) string {
	if len(members) == 0 {
		return ""
	}

	memberParts := make([]string, 0, len(members))
	for _, m := range members {
		name := "Unknown"
		if m.Name != nil && *m.Name != "" {
			name = *m.Name
		}
		memberParts = append(memberParts, fmt.Sprintf("%s (%s)", name, m.Email))
	}
	return strings.Join(memberParts, "; ")
}

func formatRoundQualified(round *int32) string {
	if round == nil {
		return ""
	}
	return strconv.Itoa(int(*round))
}

func sanitizeCSVField(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	// Replace multiple spaces with single space
	s = strings.Join(strings.Fields(s), " ")
	return s
}

type teamIdea struct {
	Title       string
	Track       string
	Description string
}

type csvRowError struct {
	teamID  string
	err     error
	message string
}

func (e *csvRowError) Error() string {
	return fmt.Sprintf("%s (team: %s): %v", e.message, e.teamID, e.err)
}

func (e *csvRowError) Unwrap() error {
	return e.err
}
