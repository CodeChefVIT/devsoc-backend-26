package dto

import "github.com/google/uuid"

type CreateTeamRequest struct {
	Name string `json:"name" validate:"required"`
}

type UpdateTeamRequest struct {
	Name           *string `json:"name"`
	TeamSize       *int32  `json:"team_size" validate:"omitempty,gt=0"`
	RoundQualified *int32  `json:"round_qualified" validate:"omitempty,gte=0"`
	IsBanned       *bool   `json:"is_banned"`
	TotalScore     *int32  `json:"total_score" validate:"omitempty,gte=0"`
}


type JoinTeamRequest struct {
	TeamCode string `json:"team_code" validate:"required"`
}
type AcceptRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type Kick struct {
	TeamId uuid.UUID `json:"id" validate:"required"`
}

type Reject struct {
	Email string `json:"email" validate:"required"`
}
