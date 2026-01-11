package dto

type BanUserRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type UnbanUserRequest struct {
	Email string `json:"email" validate:"required,email"`
}
type JoinTeamRequest struct {
	TeamCode string `json:"team_code" validate:"required"`
}
type AcceptRequest struct {
	Email string `json:"email" validate:"required,email"`
}

