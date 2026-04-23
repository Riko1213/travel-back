package dto

type RegisterRequest struct {
	FullName    string `json:"full_name" binding:"required,min=2,max=100"`
	PhoneNumber string `json:"phone_number" binding:"required,min=8,max=15"`
	Password    string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required,min=8,max=15"`
	Password    string `json:"password" binding:"required"`
}

type UpdateUserRequest struct {
	FullName         *string `json:"full_name"`
	Register         *string `json:"register_number"`
	PhoneNumber      *string `json:"phone_number"`
	PassportPhotoURL *string `json:"passport_photo_url"`
}