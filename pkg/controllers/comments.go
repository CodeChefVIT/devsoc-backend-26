package controllers

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/dto"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/models"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

func CreateComment(c echo.Context) error {
	var req dto.CreateCommentStruct
	var teamUUID pgtype.UUID
	user, ok := c.Get("user").(sqlc.User)
	if !ok {
		return c.JSON(http.StatusUnauthorized, models.Response{
			Success: false,
			Message: "User not found",
		})
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}

	ctx := context.Background()

	teamUUID, err := utils.ValidateTeamAndRound(ctx, req.TeamID, req.Round)
	if err != nil {
		switch err {
		case utils.ErrInvalidTeamID, utils.ErrInvalidRound:
			return c.JSON(http.StatusBadRequest, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		case utils.ErrTeamNotFound:
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		case utils.ErrTeamNotQualified:
			return c.JSON(http.StatusForbidden, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		default:
			log.Println("team validation err at comment creation: ", err)
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Success: false,
				Message: "internal server error",
			})
		}
	}

	if len(req.Comment) == 0 {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "comment is required",
		})
	}

	exists, err := db.Queries.CommentExistsByRound(ctx, sqlc.CommentExistsByRoundParams{
		TeamID: teamUUID,
		Round:  *req.Round,
	}) //To find if comment already exists

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: "comment not found",
			})
		}
		log.Println("comment existing check err: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}

	if exists {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "comment for this round already exists",
		})
	}

	comment, err := db.Queries.CreateComment(ctx, sqlc.CreateCommentParams{
		ID: pgtype.UUID{
			Bytes: uuid.New(),
			Valid: true,
		},
		TeamID:    teamUUID,
		Round:     *req.Round,
		Comment:   req.Comment,
		CreatedBy: user.Email,
	})

	
	if err != nil {
		log.Println("comment creation err: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "failed to create comment" + err.Error(),
		})
	}

	resp := dto.CommentResponse{
		ID:        comment.ID.String(),
		TeamID:    comment.TeamID.String(),
		Round:     comment.Round,
		Comment:   comment.Comment,
		CreatedBy: comment.CreatedBy,
		CreatedAt: comment.CreatedAt.Time,
	}

	return c.JSON(http.StatusCreated, &models.Response{
		Success: true,
		Message: "comment created",
		Data:    resp,
	})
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
			return c.JSON(http.StatusBadRequest, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		}

	}

	ctx := context.Background()

	teamUUID, err := utils.ValidateTeamAndRound(ctx, req.TeamID, req.Round)
	if err != nil {
		switch err {
		case utils.ErrInvalidTeamID, utils.ErrInvalidRound:
			return c.JSON(http.StatusBadRequest, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		case utils.ErrTeamNotFound:
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		case utils.ErrTeamNotQualified:
			return c.JSON(http.StatusForbidden, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		default:
			log.Println("team validation err at get comment: ", err)
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Success: false,
				Message: "internal server error",
			})
		}
	}

	comment, err := db.Queries.GetCommentByRound(ctx, sqlc.GetCommentByRoundParams{
		TeamID: teamUUID,
		Round:  *req.Round,
	}) //To find the comment

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: "comment not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: err.Error(),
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

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "comment fetched",
		Data:    resp,
	})

}

func UpdateComment(c echo.Context) error {
	var req dto.UpdateCommentStruct
	var teamUUID pgtype.UUID

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: err.Error(),
		})
	}

	ctx := context.Background()

	teamUUID, err := utils.ValidateTeamAndRound(ctx, req.TeamID, req.Round)
	if err != nil {
		switch err {
		case utils.ErrInvalidTeamID, utils.ErrInvalidRound:
			return c.JSON(http.StatusBadRequest, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		case utils.ErrTeamNotFound:
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		case utils.ErrTeamNotQualified:
			return c.JSON(http.StatusForbidden, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		default:
			log.Println("team validation error at update comment: ", err)
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Success: false,
				Message: "internal server error",
			})
		}
	}

	if len(req.Comment) == 0 {
		return c.JSON(http.StatusBadRequest, &models.Response{
			Success: false,
			Message: "comment is required",
		})

	}

	exists, err := db.Queries.CommentExistsByRound(ctx, sqlc.CommentExistsByRoundParams{
		TeamID: teamUUID,
		Round:  *req.Round,
	})

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: "comment not found",
			})
		}
		log.Println("error while checking for comments by round: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "internal server error",
		})
	}

	if !exists {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "comment for this round doesn't exist",
		})
	}

	updatedComment, err := db.Queries.UpdateComment(ctx, sqlc.UpdateCommentParams{
		Comment: req.Comment,
		TeamID:  teamUUID,
		Round:   *req.Round,
	})

	if err != nil {
		log.Println("error while updating comment: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "invalid team id or round number and could not update comment",
		})

	}

	resp := dto.CommentResponse{
		ID:        updatedComment.ID.String(),
		TeamID:    updatedComment.TeamID.String(),
		Round:     updatedComment.Round,
		Comment:   updatedComment.Comment,
		CreatedBy: updatedComment.CreatedBy,
		CreatedAt: updatedComment.CreatedAt.Time,
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "comment updated",
		Data:    resp,
	})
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
			return c.JSON(http.StatusBadRequest, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		}
	}

	ctx := context.Background()

	teamUUID, err := utils.ValidateTeamAndRound(ctx, req.TeamID, req.Round)
	if err != nil {
		switch err {
		case utils.ErrInvalidTeamID, utils.ErrInvalidRound:
			return c.JSON(http.StatusBadRequest, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		case utils.ErrTeamNotFound:
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		case utils.ErrTeamNotQualified:
			return c.JSON(http.StatusForbidden, &models.Response{
				Success: false,
				Message: err.Error(),
			})
		default:
			log.Println("team validation error at delete comment: ", err)
			return c.JSON(http.StatusInternalServerError, &models.Response{
				Success: false,
				Message: "internal server error",
			})
		}
	}

	exists, err := db.Queries.CommentExistsByRound(ctx, sqlc.CommentExistsByRoundParams{
		TeamID: teamUUID,
		Round:  *req.Round,
	})

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, &models.Response{
				Success: false,
				Message: "comment not found",
			})
		}
		log.Println("Error at checking for comment existence in delete comment: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "internal server error",
		})
	}

	if !exists {
		return c.JSON(http.StatusNotFound, &models.Response{
			Success: false,
			Message: "comment for this round doesn't exist",
		})
	}

	err = db.Queries.DeleteComment(ctx, sqlc.DeleteCommentParams{
		TeamID: teamUUID,
		Round:  *req.Round,
	})

	if err != nil {
		log.Println("error while deleting comment from db: ", err)
		return c.JSON(http.StatusInternalServerError, &models.Response{
			Success: false,
			Message: "could not delete comment",
		})
	}

	return c.JSON(http.StatusOK, &models.Response{
		Success: true,
		Message: "comment deleted",
	})

}
