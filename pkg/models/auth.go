package models

type CompleteProfileRequest struct {
	Name        string `json:"name" 		validate:"required,min=3,max=50"`
	RegNo		string `json:"reg_no" 		validate:"required,uppercase,regexp=^[0-9]{2}[A-Z]{3}[0-9]{4}$"`
	Email       string `json:"email" 		validate:"required,email"`
	PhoneNo     string `json:"phone_no" 	validate:"required,numeric,len=10"`
	Gender      string `json:"gender" 		validate:"required,oneof=M F O"`
	HostelBlock string `json:"hostel_block" validate:"required,alpha"`
	RoomNo      int    `json:"room_no" 		validate:"required,min=1"`
}
