package controllers

import (
	"context"
	"net/http"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

func CreateComment(c echo.Context) error {
	var req dto.CreateCommentStruct
	var teamUUID pgtype.UUID

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if req.TeamID == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid team id"})
	}

	if err := teamUUID.Scan(req.TeamID); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "invalid team_id format",
		})
	}

	if *req.Round <= 0 {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid round number"})
	}

	if len(req.Comment) == 0 {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "comment is required"})
	}

	ctx := context.Background()
	team, err := db.Queries.GetTeamById(ctx, teamUUID)

	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "team does not exist"})
	}

	if (team.RoundQualified.Int32) < (*req.Round) {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "team has not qualified for the round"})
	}

	comment, err := db.Queries.CreateComment(ctx, sqlc.CreateCommentParams{
		ID: pgtype.UUID{
			Bytes: uuid.New(),
			Valid: true,
		},
		TeamID:    teamUUID,
		Comment:   req.Comment,
		CreatedBy: "temp@gmail.com",
	})

	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to create comment"})
	}

	return c.JSON(http.StatusCreated, echo.Map{"id": comment.ID, "message": "comment created successfully"})
}

func GetComment(c echo.Context) error {
	return c.JSON(http.StatusFound, "found comment")
}
