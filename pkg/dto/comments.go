package dto

import (
	"encoding/json"
	"time"
)

type CreateCommentStruct struct {
	TeamID  string          `json:"team_id" validate:"required"`
	Round   *int32          `json:"round" validate:"required,gte=0"`
	Comment json.RawMessage `json:"comment" validate:"required"`
}

type UpdateCommentStruct struct {
	TeamID  string          `json:"team_id" validate:"required"`
	Round   *int32          `json:"round" validate:"required, gte=0"`
	Comment json.RawMessage `json:"comment" validate:"required"`
}

type GetCommentStruct struct {
	TeamID string `json:"team_id" validate:"required"`
	Round  *int32 `json:"round" validate:"required"`
}

type CommentResponse struct {
	ID        string          `json:"id"`
	TeamID    string          `json:"team_id"`
	Round     int32           `json:"round"`
	Comment   json.RawMessage `json:"comment"`
	CreatedBy string          `json:"created_by"`
	CreatedAt time.Time       `json:"created_at"`
}
