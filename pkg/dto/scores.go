package dto

import (
	"encoding/json"
	//"github.com/google/uuid"
)

type CreateScoreStruct struct {
	TeamID         string          `json:"team_id" validate:"required"`
	Panel          json.RawMessage `json:"panel" validate:"required"`
	Design         *int32          `json:"design" validate:"omitempty,gte=0"`
	Implementation *int32          `json:"implementation" validate:"omitempty,gte=0"`
	Presentation   *int32          `json:"presentation" validate:"omitempty,gte=0"`
	Round          *int32          `json:"round" validate:"required,gte=0"`
}
