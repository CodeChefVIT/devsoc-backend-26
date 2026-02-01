package dto

type BanUserRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type UnbanUserRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type CompleteProfileRequest struct {
	RegNo       string `json:"registration_number" validate:"required,uppercase,regno"`
	PhoneNo     string `json:"phone" validate:"required,numeric,len=10"`
	Gender      string `json:"gender" validate:"required,oneof=M F O"`
	Residency   string `json:"residency" validate:"required,oneof=hosteller dayscholar"`
	HostelBlock string `json:"hostel_block" validate:"omitempty,alpha,len=1"`
	GithubProfile string `json:"github_profile"`
	RoomNo      int    `json:"room_number" validate:"omitempty,min=1"`
}
