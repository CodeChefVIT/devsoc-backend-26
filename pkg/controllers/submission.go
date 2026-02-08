package controllers

import (
	"errors"
	"log"
	"net/http"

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

func CreateSubmission(c echo.Context) error {
	ctx := c.Request().Context()

	email, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, &models.Response{
			Success: false,
			Message: "Unauthorized",
		})
	}

	var req dto.Create
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid request payload",
		})

	}

	if errors := utils.ValSub(
		req.Title,
		req.Description,
		req.GithubLink,
		req.FigmaLink,
		req.OtherLink,
	); len(errors) > 0 {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: errors,
		})
	}

	teamID, err := db.Queries.GetTeamIDByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "User or team not found",
		})

	}

	exists, err := db.Queries.Submission(ctx, teamID)
	if err != nil {
		log.Println("Error while checking for existing submission on creation: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Internal error",
		})

	}

	if exists {
		return c.JSON(http.StatusConflict, &models.Response{
			Success: false,
			Message: "Submission already exists for this team",
		})
	}

	submission, err := db.Queries.CreateSubmission(ctx, sqlc.CreateSubmissionParams{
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
		log.Println("Error while creating submission on db: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to create submission",
		})
	}

	return c.JSON(http.StatusCreated, &models.Response{
		Success: true,
		Message: "Submission created successfully",
		Data:    submission,
	})
}

func UpdateSubmission(c echo.Context) error {
	ctx := c.Request().Context()

	email, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, &models.Response{
			Success: false,
			Message: "Unauthorized",
		})
	}

	var req dto.Update
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid request payload",
		})
	}
	teamID, err := db.Queries.GetTeamIDByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "User or team not found",
		})
	}

	submission, err := db.Queries.UpdateSubmission(ctx, sqlc.UpdateSubmissionParams{
		TeamID:      teamID,
		Title:       req.Title,
		Description: req.Description,
		GithubLink:  req.GithubLink,
		FigmaLink:   req.FigmaLink,
		OtherLink:   req.OtherLink,
	})
	if err != nil {
		log.Println("Error while updating submission on db: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to update submission",
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Submission updated successfully",
		Data:    submission,
	})
}

func GetSubmission(c echo.Context) error {
	ctx := c.Request().Context()

	email, ok := c.Get("email").(string)
	if !ok {
		email = c.QueryParam("email")
		if email == "" {
			return c.JSON(http.StatusUnauthorized, &models.Response{
				Success: false,
				Message: "Unauthorized: email required",
			})
		}
	}

	teamID, err := db.Queries.GetTeamIDByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "User or team not found",
		})
	}

	submission, err := db.Queries.GetSubmissionByTeamID(ctx, teamID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: "Submission not found",
			})

		}
		log.Println("Error while getting submission from db: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to fetch submission",
		})

	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Submission fetched successfully",
		Data:    submission,
	})
}
