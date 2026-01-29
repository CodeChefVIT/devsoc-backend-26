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
type CompleteProfileRequest struct {
	Name        string `json:"name" validate:"required,max=50"`
	RegNo       string `json:"registration_number" validate:"required,uppercase,regno"`
	Email       string `json:"email" validate:"required,email"`
	PhoneNo     string `json:"phone" validate:"required,numeric,len=10"`
	Gender      string `json:"gender" validate:"required,oneof=M F O"`
	HostelBlock string `json:"hostel_block" validate:"required,alpha,len=1"`
	RoomNo      int    `json:"room_number" validate:"required,min=1"`
}
