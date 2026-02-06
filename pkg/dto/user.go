package dto

import (
	"github.com/jackc/pgx/v5/pgtype"
)

type BanUserRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type UnbanUserRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type CompleteProfileRequest struct {
	Name          string `json:"name" validate:"omitempty"`
	RegNo         string `json:"regNo"`
	PhoneNo       string `json:"phone" validate:"required,numeric,len=10"`
	Gender        string `json:"gender" validate:"required,oneof=M F O"`
	Residency     string `json:"residency" validate:"required,oneof=hosteller dayscholar"`
	HostelBlock   string `json:"hostel_block" validate:"omitempty,max=10"`
	GithubProfile string `json:"github_profile"`
	RoomNo        string   `json:"room_number" validate:"omitempty,min=1"`
}

type UserData struct {
	ID                pgtype.UUID `json:"id"`
	TeamID            pgtype.UUID `json:"team_id"`
	Name              *string     `json:"name"`
	Email             string      `json:"email"`
	RegNo             *string     `json:"reg_no"`
	PhoneNo           *string     `json:"phone_no"`
	Gender            *string     `json:"gender"`
	HostelBlock       *string     `json:"hostel_block"`
	RoomNo            *string      `json:"room_no"`
	GithubProfile     *string     `json:"github_profile"`
	Residency         string      `json:"residency"`
	ProfilePic        *string     `json:"profile_pic"`
	Role              string      `json:"role"`
	IsProfileComplete bool        `json:"is_profile_complete"`
	IsLeader          bool        `json:"is_leader"`
	IsBanned          bool        `json:"is_banned"`
}
