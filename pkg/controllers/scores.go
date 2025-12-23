package controllers

import (
	"net/http"
	"strconv"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

func SetScore(c echo.Context) error {
	ctx := c.Request().Context()

	var req dto.CreateScoreStruct
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	teamUUIDRaw, err := uuid.Parse(req.TeamID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid team_id"})
	}

	teamUUID := pgtype.UUID{
		Bytes: teamUUIDRaw,
		Valid: true,
	}

	if req.Round == nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "round kaun daalega re"})
	}
	roundVal := *req.Round

	if len(req.Panel) == 0 {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "chupke chupke review na daale re"})
	}

	team, err := db.Queries.GetTeamById(ctx, teamUUID)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "team hai hi nahi TwT"})
	}

	if !team.RoundQualified.Valid {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "team qualification not set"})
	}

	if roundVal > team.RoundQualified.Int32 {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "team not qualified for this round"})
	}

	_, err = db.Queries.GetScoreByTeamAndRound(ctx, sqlc.GetScoreByTeamAndRoundParams{
		TeamID: teamUUID,
		Round:  roundVal,
	})

	if err == nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "score for this round already exists"})
	}

	if err.Error() != "no rows in result set" {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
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
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, utils.ToScoreResponse(score))
}

func GetAllScores(c echo.Context) error {
	ctx := c.Request().Context()

	scores, err := db.Queries.GetAllScores(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	resp := make([]dto.ScoreResponse, 0, len(scores))
	for _, score := range scores {
		resp = append(resp, utils.ToScoreResponse(score))
	}

	return c.JSON(http.StatusOK, resp)
}

func GetScoresByRound(c echo.Context) error {
	ctx := c.Request().Context()

	round, err := strconv.Atoi(c.Param("round"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid round"})
	}

	scores, err := db.Queries.GetScoresByRound(ctx, int32(round))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	resp := make([]dto.ScoreResponse, 0, len(scores))
	for _, score := range scores {
		resp = append(resp, utils.ToScoreResponse(score))
	}

	return c.JSON(http.StatusOK, resp)
}

func GetScoresByTeam(c echo.Context) error {
	ctx := c.Request().Context()

	teamIDRaw, err := uuid.Parse(c.Param("team_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid team_id"})
	}

	teamID := pgtype.UUID{
		Bytes: teamIDRaw,
		Valid: true,
	}

	scores, err := db.Queries.GetScoresByTeam(ctx, teamID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	resp := make([]dto.ScoreResponse, 0, len(scores))
	for _, score := range scores {
		resp = append(resp, utils.ToScoreResponse(score))
	}

	return c.JSON(http.StatusOK, resp)
}

func UpdateScore(c echo.Context) error {
	ctx := c.Request().Context()

	scoreIDRaw, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid score id"})
	}

	var req dto.UpdateScoreStruct
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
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
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, utils.ToScoreResponse(score))
}
func DeleteScore(c echo.Context) error {
	ctx := c.Request().Context()

	scoreIDRaw, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid score id"})
	}

	_, err = db.Queries.DeleteScore(ctx, pgtype.UUID{
		Bytes: scoreIDRaw,
		Valid: true,
	})
	if err != nil {
		if err.Error() == "no rows in result set" {
			return c.JSON(http.StatusNotFound, echo.Map{"error": "score not found"})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "score successfully deleted",
	})
}

