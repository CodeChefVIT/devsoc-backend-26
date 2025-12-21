package controllers

import (
	"net/http"

	"encoding/json"

	"github.com/CodeChefVIT/devsoc-backend-26/internal/db"
	"github.com/CodeChefVIT/devsoc-backend-26/internal/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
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

    var design int32
    if req.Design != nil {
        design = *req.Design
    }

    var implementation int32
    if req.Implementation != nil {
        implementation = *req.Implementation
    }

    var presentation int32
    if req.Presentation != nil {
        presentation = *req.Presentation
    }

    params := sqlc.CreateScoreParams{
        ID: pgtype.UUID{
            Bytes: uuid.New(),
            Valid: true,
        },
        TeamID:         teamUUID,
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

    var panel json.RawMessage = json.RawMessage(score.Panel)

    return c.JSON(http.StatusOK, echo.Map{
        "id":             score.ID,
        "round":          score.Round,
        "design":         score.Design,
        "implementation": score.Implementation,
        "presentation":   score.Presentation,
        "panel":          panel,
    })
}
