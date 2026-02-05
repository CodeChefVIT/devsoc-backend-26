package dto

import "github.com/google/uuid"

type CreateTeamRequest struct {
	Name string `json:"name" validate:"required"`
}

type UpdateTeamRequest struct {
	Name           *string `json:"name"`
	TeamSize       *int32  `json:"team_size" validate:"omitempty,gt=0"`
	
}


type JoinTeamRequest struct {
	TeamCode string `json:"team_code" validate:"required"`
}
type AcceptRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type Kick struct {
	Id uuid.UUID `json:"id" validate:"required"`
}

type Reject struct {
	Email string `json:"email" validate:"required"`
}
