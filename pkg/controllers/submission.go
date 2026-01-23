package controllers

import (
	"errors"
	"net/http"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

func CreateSubmission(c echo.Context) error {
	ctx := c.Request().Context()

	email, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"message": "Unauthorized",
		})
	}

	var req dto.Create
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Invalid request",
		})
	}

	if errors := utils.ValSub(
		req.Title,
		req.Description,
		req.GithubLink,
		req.FigmaLink,
		req.OtherLink,
	); len(errors) > 0 {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": errors,
		})
	}

	teamID, err := db.Queries.GetTeamIDByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"message": "User or team not found",
		})
	}

	exists, err := db.Queries.Submission(ctx, teamID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Internal error",
		})
	}

	if exists {
		return c.JSON(http.StatusConflict, echo.Map{
			"message": "Submission already exists for this team",
		})
	}

	err = db.Queries.CreateSubmission(ctx, sqlc.CreateSubmissionParams{
		ID: pgtype.UUID{
			Bytes: uuid.New(),
			Valid: true,
		},
		Title:       req.Title,
		Description: req.Description,
		Track:       req.Track,
		GithubLink:  req.GithubLink,
		FigmaLink:   req.FigmaLink,
		OtherLink:   req.OtherLink,
		TeamID:      teamID,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Failed to create submission",
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "Submission created successfully!",
	})
}

func UpdateSubmission(c echo.Context) error {
	ctx := c.Request().Context()

	email, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"message": "Unauthorized",
		})
	}

	var req dto.Update
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": "Invalid request",
		})
	}
	teamID, err := db.Queries.GetTeamIDByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"message": "User or team not found",
		})
	}

	err = db.Queries.UpdateSubmission(ctx, sqlc.UpdateSubmissionParams{
		TeamID:     teamID,
		Title:      req.Title,
		GithubLink: req.GithubLink,
		FigmaLink:  req.FigmaLink,
		OtherLink:  req.OtherLink,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Failed to update submission",
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "Submission updated successfully!",
	})
}

func GetSubmission(c echo.Context) error {
	ctx := c.Request().Context()

	// Try to get email from context (set by JWT middleware)
	email, ok := c.Get("email").(string)
	if !ok {
		// For testing: get email from query parameter
		email = c.QueryParam("email")
		if email == "" {
			return c.JSON(http.StatusUnauthorized, echo.Map{
				"message": "Unauthorized: email required (provide as query param 'email' for testing)",
			})
		}
	}

	teamID, err := db.Queries.GetTeamIDByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"message": "User or team not found",
		})
	}

	submission, err := db.Queries.GetSubmissionByTeamID(ctx, teamID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.JSON(http.StatusNotFound, echo.Map{
				"message": "Submission not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"message": "Failed to fetch submission",
		})
	}

	return c.JSON(http.StatusOK, submission)
}
