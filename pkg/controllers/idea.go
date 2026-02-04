package controllers

import (
	"log"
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

func CreateIdea(c echo.Context) error {
	ctx := c.Request().Context()

	email, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, &models.Response{
			Success: false,
			Message: "Unauthorized",
		})
	}

	user, err := db.Queries.GetUserByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "User does not exits",
		})
	}

	if !user.IsLeader {
		return c.JSON(http.StatusForbidden, &models.Response{
			Success: false,
			Message: "Only team leaders can create ideas",
		})
	}

	var req dto.CreateIdeaRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid request",
		})
	}

	isSelected := false
	isSelected = req.IsSelected

	if errors := utils.IdeaCreateVal(
		req.Title,
		req.Description,
		req.Track,
	); len(errors) > 0 {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Validation failed",
			Data:    errors,
		})
	}

	teamID, err := db.Queries.GetTeamIDByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "User or team not found",
		})
	}

	exists, err := db.Queries.Ideas(ctx, teamID)
	if err != nil {
		log.Println("Error while checking for existing idea", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Internal error",
		})
	}

	if exists {
		return c.JSON(http.StatusConflict, &models.Response{
			Success: false,
			Message: "Idea already exists for this team",
		})
	}

	idea, err := db.Queries.CreateIdea(ctx, sqlc.CreateIdeaParams{
		ID: pgtype.UUID{
			Bytes: uuid.New(),
			Valid: true,
		},
		Title:       req.Title,
		Description: req.Description,
		Track:       req.Track,
		TeamID:      teamID,
		IsSelected:  isSelected,
	})
	if err != nil {
		log.Println("Error while creating idea in db: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to create idea",
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Idea created successfully!",
		Data:    idea,
	})
}

func UpdateIdea(c echo.Context) error {
	ctx := c.Request().Context()

	email, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, &models.Response{
			Success: false,
			Message: "Unauthorized",
		})

	}

	user, err := db.Queries.GetUserByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "User does not exist",
		})
	}

	if !user.IsLeader {
		return c.JSON(http.StatusForbidden, &models.Response{
			Success: false,
			Message: "Only team leaders can update ideas",
		})
	}

	var req dto.UpdateIdeaRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid request body",
		})
	}

	if errors := utils.IdeaUpdateVal(
		req.Title,
		req.Description,
		req.Track,
	); len(errors) > 0 {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Validation failed",
			Data:    errors,
		})
	}

	teamID, err := db.Queries.GetTeamIDByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "User or team not found",
		})
	}

	exists, err := db.Queries.Ideas(ctx, teamID)
	if err != nil {
		log.Println("Error at update comment while checking for existing idea", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Internal server error",
		})
	}

	if !exists {
		return c.JSON(http.StatusConflict, &models.Response{
			Success: false,
			Message: "Idea does not exist",
		})
	}

	idea, err := db.Queries.UpdateIdea(ctx, sqlc.UpdateIdeaParams{
		ID:          req.ID,
		Title:       req.Title,
		Description: req.Description,
		Track:       req.Track,
		IsSelected:  req.IsSelected,
	})
	if err != nil {
		log.Println("Error while updating idea in db: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to update idea",
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Idea updated successfully",
		Data:    idea,
	})
}

func GetallIdeas(c echo.Context) error {
	ctx := c.Request().Context()

	email, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, &models.Response{
			Success: false,
			Message: "Unauthorized",
		})

	}

	teamID, err := db.Queries.GetTeamIDByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "Please join a team or create one",
		})
	}

	limit := int32(10)
	if l := c.QueryParam("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = int32(parsed)
		}
	}

	params := sqlc.GetAllIdeasParams{
		Column1: teamID,
		Limit:   limit,
	}

	ideas, err := db.Queries.GetAllIdeas(ctx, params)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to fetch ideas",
			Data:    err,
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Ideas fetched successfully",
		Data:    ideas,
	})
}

func GetIdea(c echo.Context) error {
	ctx := c.Request().Context()

	ideaIDStr := c.Param("id")
	if ideaIDStr == "" {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Idea ID is required",
		})

	}

	var ideaID pgtype.UUID
	if err := ideaID.Scan(ideaIDStr); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "Invalid Idea ID",
		})
	}

	idea, err := db.Queries.GetIdea(ctx, ideaID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: "Idea not found",
			})
		}
		log.Println("Error while getting idea: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to fetch idea",
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Idea fetched",
		Data:    idea,
	})
}

func GetIdeaByTeamID(c echo.Context) error {
	ctx := c.Request().Context()

	email, ok := c.Get("email").(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, &models.Response{
			Success: false,
			Message: "Unauthorized",
		})
	}

	teamID, err := db.Queries.GetTeamIDByEmail(ctx, email)
	if err != nil {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "Please join a team or create one",
		})
	}

	idea, err := db.Queries.GetIdeaByTeamID(ctx, teamID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: "Idea not found for this team",
			})
		}
		log.Println("Error while getting idea by team id: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "Failed to fetch idea",
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "Idea fetched successfully",
		Data:    idea,
	})
}
