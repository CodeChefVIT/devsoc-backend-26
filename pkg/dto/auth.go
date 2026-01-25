package dto

type VerifyOTP struct {
		Email    string `json:"email"   validate:"required,email"`
		OTP      string `json:"otp"      validate:"required,len=6"`
}
type RequestOTP struct {
		Email string `json:"email" validate:"required,email"`
	}