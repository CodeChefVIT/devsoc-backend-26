package controllers

import (
	"net/http"
	"strconv"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)


func GetIdeasByTrack(c echo.Context) error {
	ctx := c.Request().Context()
	search := c.QueryParam("search")
	limit, cursorID, err := utils.ParseLimitAndCursor(c, 10)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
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
			Status:  "fail",
			Message: err.Error(),
		})
	}
	nextCursor := utils.GetNextCursor(ideas)
	return c.JSON(http.StatusOK, &models.Response{
		Status:  "success",
		Message: "ideas fetched successfully",
		Data: map[string]interface{}{
			"ideas":       ideas,
			"next_cursor": nextCursor, // just to check cursor pagination
		},
	})
}



func GetAllIdeas(c echo.Context)error{
	ctx := c.Request().Context()
	limit, cursor, e := utils.ParseLimitAndCursor(c, 10)
	if e!=nil{
		return c.JSON(http.StatusBadRequest,&models.Response{
			Status: "fail",
			Message: e.Error(),
		})
	}
	idea, err := db.Queries.GetAllIdeas(ctx, sqlc.GetAllIdeasParams{
		Column1: cursor,
		Limit:limit,
	})
	if err!=nil{
		return c.JSON(http.StatusInternalServerError,&models.Response{
			Status: "error",
			Message:err.Error(),
		})
	}
	return c.JSON(http.StatusOK, &models.Response{
		Status:"success",
		Data:idea,
	})
}


func GetLeaderBoard(c echo.Context) error {
	ctx := c.Request().Context()

	name := c.QueryParam("name")
	limit, cursor, err := utils.ParseLimitAndCursor(c, 10)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Status:  "fail",
			Message: err.Error(),
		})
	}
	var cursorTotal pgtype.Int8
	if ct := c.QueryParam("cursor_total"); ct != "" {
		if v, err := strconv.ParseInt(ct, 10, 64); err == nil {
			cursorTotal = pgtype.Int8{
				Int64: v,
				Valid: true,
			}
		} else {
			cursorTotal = pgtype.Int8{Valid: false}
		}
	} else {
		cursorTotal = pgtype.Int8{Valid: false}
	}
	if !cursor.Valid {
		cursor = pgtype.UUID{Valid: false}
	}
	var nameParam pgtype.Text
	if name != "" {
    nameParam = pgtype.Text{
        String: name,
        Valid:  true,
    }
	} else {
		nameParam = pgtype.Text{Valid: false}
	}

	rows, err := db.Queries.GetLeaderboard(ctx, sqlc.GetLeaderboardParams{
		Limit:        limit,
		CursorTeamID: cursor,
		CursorTotal:  cursorTotal,
		Name:         nameParam,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Status:  "fail",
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
            TeamID:       row.TeamID,
            TeamName:     row.TeamName,
            Rounds:       []models.Round{},
            OverallTotal: int(row.OverallTotal),
        })
        idx = len(leaderboard) - 1
        teamIndex[teamID] = idx
    }

		leaderboard[idx].Rounds = append(
			leaderboard[idx].Rounds,
			models.Round{
				Round:          int(row.Round),
				Design:         int(row.Design),
				Implementation: int(row.Implementation),
				Presentation:   int(row.Presentation),
				RoundTotal:     int(row.RoundTotal),
			},
		)

		nextCursorTeam = row.TeamID
		nextCursorTotal = row.OverallTotal
	}
	return c.JSON(http.StatusOK, &models.Response{
		Status:  "success",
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
