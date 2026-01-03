package controllers

import (
	"context"
	"database/sql"
	"errors"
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

func CreateComment(c echo.Context) error {
	var req dto.CreateCommentStruct
	var teamUUID pgtype.UUID

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	ctx := context.Background()

	teamUUID, err := utils.ValidateTeamAndRound(ctx, req.TeamID, req.Round)
	if err != nil {
		switch err {
		case utils.ErrInvalidTeamID, utils.ErrInvalidRound:
			return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
		case utils.ErrTeamNotFound:
			return c.JSON(http.StatusNotFound, echo.Map{"error": err.Error()})
		case utils.ErrTeamNotQualified:
			return c.JSON(http.StatusForbidden, echo.Map{"error": err.Error()})
		default:
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
		}
	}

	if len(req.Comment) == 0 {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "comment is required"})
	}

	exists, err := db.Queries.CommentExistsByRound(ctx, sqlc.CommentExistsByRoundParams{
		TeamID: teamUUID,
		Round:  *req.Round,
	}) //To find if comment already exists

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, echo.Map{
				"error": "comment not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": err.Error(),
		})
	}

	if exists {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "comment for this round already exists"})
	}

	comment, err := db.Queries.CreateComment(ctx, sqlc.CreateCommentParams{
		ID: pgtype.UUID{
			Bytes: uuid.New(),
			Valid: true,
		},
		TeamID:    teamUUID,
		Round:     *req.Round,
		Comment:   req.Comment,
		CreatedBy: "testing@gmail.com",
	})

	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to create comment" + err.Error()})
	}

	resp := dto.CommentResponse{
		ID:        comment.ID.String(),
		TeamID:    comment.TeamID.String(),
		Round:     comment.Round,
		Comment:   comment.Comment,
		CreatedBy: comment.CreatedBy,
		CreatedAt: comment.CreatedAt.Time,
	}

	return c.JSON(http.StatusCreated, echo.Map{"message": "comment created", "comment": resp})
}

func GetComment(c echo.Context) error {
	var req dto.GetCommentStruct
	var teamUUID pgtype.UUID

	// Support query params for GET requests (team_id & round)
	teamParam := c.QueryParam("team_id")
	roundParam := c.QueryParam("round")
	if teamParam != "" || roundParam != "" {
		req.TeamID = teamParam
		if roundParam != "" {
			if v, err := strconv.Atoi(roundParam); err == nil {
				r := int32(v)
				req.Round = &r
			}
		}
	} else {
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
		}
	}

	ctx := context.Background()

	teamUUID, err := utils.ValidateTeamAndRound(ctx, req.TeamID, req.Round)
	if err != nil {
		switch err {
		case utils.ErrInvalidTeamID, utils.ErrInvalidRound:
			return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
		case utils.ErrTeamNotFound:
			return c.JSON(http.StatusNotFound, echo.Map{"error": err.Error()})
		case utils.ErrTeamNotQualified:
			return c.JSON(http.StatusForbidden, echo.Map{"error": err.Error()})
		default:
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "internal error"})
		}
	}

	comment, err := db.Queries.GetCommentByRound(ctx, sqlc.GetCommentByRoundParams{
		TeamID: teamUUID,
		Round:  *req.Round,
	}) //To find the comment

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, echo.Map{
				"error": "comment not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": err.Error(),
		})
	}

	resp := dto.CommentResponse{
		ID:        comment.ID.String(),
		TeamID:    comment.TeamID.String(),
		Round:     comment.Round,
		Comment:   comment.Comment, // Raw JSON, NOT base64
		CreatedBy: comment.CreatedBy,
		CreatedAt: comment.CreatedAt.Time,
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "comment fetched", "comment": resp})
}

func UpdateComment(c echo.Context) error {
	var req dto.UpdateCommentStruct
	var teamUUID pgtype.UUID

	if err := c.Bind(&req); err != nil {
		return (c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()}))
	}

	ctx := context.Background()

	teamUUID, err := utils.ValidateTeamAndRound(ctx, req.TeamID, req.Round)
	if err != nil {
		switch err {
		case utils.ErrInvalidTeamID, utils.ErrInvalidRound:
			return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
		case utils.ErrTeamNotFound:
			return c.JSON(http.StatusNotFound, echo.Map{"error": err.Error()})
		case utils.ErrTeamNotQualified:
			return c.JSON(http.StatusForbidden, echo.Map{"error": err.Error()})
		default:
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "internal error"})
		}
	}

	if len(req.Comment) == 0 {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "comment is required"})
	}

	exists, err := db.Queries.CommentExistsByRound(ctx, sqlc.CommentExistsByRoundParams{
		TeamID: teamUUID,
		Round:  *req.Round,
	})

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, echo.Map{
				"error": "comment not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "internal server error",
		})
	}

	if !exists {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "comment for this round doesn't exist"})
	}

	updatedComment, err := db.Queries.UpdateComment(ctx, sqlc.UpdateCommentParams{
		Comment: req.Comment,
		TeamID:  teamUUID,
		Round:   *req.Round,
	})

	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "invalid team id or round number and could not update comment"})
	}

	resp := dto.CommentResponse{
		ID:        updatedComment.ID.String(),
		TeamID:    updatedComment.TeamID.String(),
		Round:     updatedComment.Round,
		Comment:   updatedComment.Comment,
		CreatedBy: updatedComment.CreatedBy,
		CreatedAt: updatedComment.CreatedAt.Time,
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "comment updated", "comment": resp})
}

func DeleteComment(c echo.Context) error {
	var req dto.GetCommentStruct
	var teamUUID pgtype.UUID

	// Support query params for delete as well
	teamParam := c.QueryParam("team_id")
	roundParam := c.QueryParam("round")
	if teamParam != "" || roundParam != "" {
		req.TeamID = teamParam
		if roundParam != "" {
			if v, err := strconv.Atoi(roundParam); err == nil {
				r := int32(v)
				req.Round = &r
			}
		}
	} else {
		if err := c.Bind(&req); err != nil {
			return (c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()}))
		}
	}

	ctx := context.Background()

	teamUUID, err := utils.ValidateTeamAndRound(ctx, req.TeamID, req.Round)
	if err != nil {
		switch err {
		case utils.ErrInvalidTeamID, utils.ErrInvalidRound:
			return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
		case utils.ErrTeamNotFound:
			return c.JSON(http.StatusNotFound, echo.Map{"error": err.Error()})
		case utils.ErrTeamNotQualified:
			return c.JSON(http.StatusForbidden, echo.Map{"error": err.Error()})
		default:
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "internal error"})
		}
	}

	exists, err := db.Queries.CommentExistsByRound(ctx, sqlc.CommentExistsByRoundParams{
		TeamID: teamUUID,
		Round:  *req.Round,
	})

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, echo.Map{
				"error": "comment not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "internal server error",
		})
	}

	if !exists {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "comment for this round doesn't exist"})
	}

	err = db.Queries.DeleteComment(ctx, sqlc.DeleteCommentParams{
		TeamID: teamUUID,
		Round:  *req.Round,
	})

	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "invalid team id or round number and could not delete comment"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "comment deleted"})
}
