package dto

type SignUp struct {
	Name          string `json:"name" validate:"required,min=2,max=100"`
	Email         string `json:"email" validate:"required,email"`
	PhoneNo       string `json:"phone_no" validate:"required,len=10"`
	RegNo         string `json:"reg_no" validate:"required"`
	Gender        string `json:"gender" validate:"required,oneof=Male Female Other"`
	HostelBlock   string `json:"hostel_block" validate:"required"`
	RoomNo        int32  `json:"room_no" validate:"required,min=1"`
	GithubProfile string `json:"github_profile" validate:"omitempty,url"`
	Role          string `json:"role" validate:"required,oneof=Participant Admin"`
}

type Verify struct {
	Email string `json:"email"   validate:"required,email"`
	OTP   string `json:"otp"      validate:"required,len=6"`
}
type RequestOTP struct {
	Email string `json:"email"`
}
