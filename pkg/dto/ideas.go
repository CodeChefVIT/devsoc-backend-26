package dto

import "github.com/jackc/pgx/v5/pgtype"

type CreateIdeaRequest struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description" validate:"required"`
	Track       string `json:"track" validate:"required"`
	IsSelected  bool `json:"is_selected"`
}

type UpdateIdeaRequest struct {
	ID          pgtype.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Track       string    `json:"track"`
	IsSelected  bool      `json:"is_selected"`
}

