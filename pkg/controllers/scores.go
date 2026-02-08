package controllers

import (
	"net/http"
	"strconv"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

func SetScore(c echo.Context) error {
	ctx := c.Request().Context()

	var req dto.CreateScoreStruct
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid request payload",
		})
	}

	teamUUIDRaw, err := uuid.Parse(req.TeamID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "invalid team_id",
		})
	}
	teamUUID := pgtype.UUID{
		Bytes: teamUUIDRaw,
		Valid: true,
	}
	if req.Round == nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Round is required",
		})
	}
	roundVal := *req.Round
	if len(req.Panel) == 0 {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Panel is required",
		})
	}
	team, err := db.Queries.GetTeamById(ctx, teamUUID)
	if err != nil {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "Team not found",
		})
	}
	if team.RoundQualified == nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Team qualification not set",
		})
	}
	if roundVal > *team.RoundQualified {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Team not qualified for this round",
		})
	}

	_, err = db.Queries.GetScoreByTeamAndRound(ctx, sqlc.GetScoreByTeamAndRoundParams{
		TeamID: teamUUID,
		Round:  roundVal,
	})

	if err == nil {
		return c.JSON(http.StatusConflict, &models.Response{
			Success: false,
			Message: "Score for this round already exists",
		})
	}

	if err != pgx.ErrNoRows {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Could not get existing score",
		})
	}

	var design, implementation, presentation int32
	if req.Design != nil {
		design = *req.Design
	}
	if req.Implementation != nil {
		implementation = *req.Implementation
	}
	if req.Presentation != nil {
		presentation = *req.Presentation
	}

	params := sqlc.CreateScoreParams{
		ID: pgtype.UUID{
			Bytes: uuid.New(),
			Valid: true,
		},
		TeamID:         teamUUID,
		TeamName:       team.Name,
		Design:         design,
		Implementation: implementation,
		Presentation:   presentation,
		Round:          roundVal,
		Panel:          req.Panel,
	}

	score, err := db.Queries.CreateScore(ctx, params)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to create score",
		})
	}
	total := design + implementation + presentation
	if total > 0 {
		err := db.Queries.UpdateTeamScore(ctx, sqlc.UpdateTeamScoreParams{
			TotalScore: total,
			ID:         teamUUID,
		})
		if err != nil {
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Success: false,
				Message: "Failed to update team total score",
			})
		}
	}
	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Score set successfully",
		Data:    utils.ToScoreResponse(score),
	})
}

func GetAllScores(c echo.Context) error {
	ctx := c.Request().Context()

	scores, err := db.Queries.GetAllScores(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to fetch scores",
		})
	}

	resp := make([]dto.ScoreResponse, 0, len(scores))
	for _, score := range scores {
		resp = append(resp, utils.ToScoreResponse(score))
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Scores fetched successfully",
		Data:    resp,
	})
}

func GetScoresByRound(c echo.Context) error {
	ctx := c.Request().Context()

	round, err := strconv.Atoi(c.Param("round"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid round",
		})
	}

	scores, err := db.Queries.GetScoresByRound(ctx, int32(round))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to fetch scores",
		})
	}

	resp := make([]dto.ScoreResponse, 0, len(scores))
	for _, score := range scores {
		resp = append(resp, utils.ToScoreResponse(score))
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Scores fetched successfully",
		Data:    resp,
	})
}

func GetScoresByTeam(c echo.Context) error {
	ctx := c.Request().Context()

	teamIDRaw, err := uuid.Parse(c.Param("team_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid team_id",
			Data:    err,
		})
	}

	teamID := pgtype.UUID{
		Bytes: teamIDRaw,
		Valid: true,
	}

	scores, err := db.Queries.GetScoresByTeam(ctx, teamID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to fetch scores",
			Data:    err,
		})
	}

	resp := make([]dto.ScoreResponse, 0, len(scores))
	for _, score := range scores {
		resp = append(resp, utils.ToScoreResponse(score))
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Scores fetched successfully",
		Data:    resp,
	})
}

func UpdateScore(c echo.Context) error {
	ctx := c.Request().Context()

	scoreIDRaw, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid score id",
			Data:    err,
		})
	}

	var req dto.UpdateScoreStruct
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid request payload",
			Data:    err,
		})
	}

	score, err := db.Queries.UpdateScore(ctx, sqlc.UpdateScoreParams{
		ID: pgtype.UUID{
			Bytes: scoreIDRaw,
			Valid: true,
		},
		Design:         req.Design,
		Implementation: req.Implementation,
		Presentation:   req.Presentation,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to update score",
			Data:    err,
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Score updated successfully",
		Data:    utils.ToScoreResponse(score),
	})
}
func DeleteScore(c echo.Context) error {
	ctx := c.Request().Context()

	scoreIDRaw, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid score id",
			Data:    err,
		})
	}

	round, err := strconv.Atoi(c.Param("round"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid round",
			Data:    err,
		})
	}

	score, err := db.Queries.DeleteScore(ctx, sqlc.DeleteScoreParams{
		ID: pgtype.UUID{
			Bytes: scoreIDRaw,
			Valid: true,
		},
		Round: int32(round),
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: "Score not found",
				Data:    err,
			})
		}
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to delete score",
			Data:    err,
		})
	}

	negativeTotal := -(score.Design + score.Implementation + score.Presentation)
	if negativeTotal != 0 {
		err := db.Queries.UpdateTeamScore(ctx, sqlc.UpdateTeamScoreParams{
			TotalScore: negativeTotal,
			ID:         score.TeamID,
		})
		if err != nil {
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Success: false,
				Message: "Failed to update team total score",
				Data:    err,
			})
		}
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Score successfully deleted",
		Data:    utils.ToScoreResponse(score),
	})
}
