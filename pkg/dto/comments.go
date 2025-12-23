package dto

import "encoding/json"

type CreateCommentStruct struct {
	TeamID  string          `json:"team_id" validate:"required"`
	Round   *int32          `json:"round" validate:"required,gte=0"`
	Comment json.RawMessage `json:"comment" validate:"required"`
}

type UpdateCommentStruct struct {
	Round   *int32          `json:"round" validate:"required, gte=0"`
	Comment json.RawMessage `json:"comment" validate:"required"`
}
