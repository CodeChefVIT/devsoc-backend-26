package dto

type Login struct {
	Email  string `json:"email"   validate:"required,email"`
	Secret string `json:"otp"      validate:"required,len=6"`
}
type Signup struct {
	Email string `json:"email" validate:"required,email"`
}
