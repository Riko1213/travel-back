package dto

type CreateVisaApplicationRequest struct {
	UserID         string  `json:"user_id" binding:"required"`
	VisaID         string  `json:"visa_id" binding:"required"`
	VisaGroupID    string  `json:"visa_group_id" binding:"required"`
	PassportNumber string  `json:"passport_number" binding:"required"`
	TravelDate     *string `json:"travel_date"`
	Notes          *string `json:"notes"`
}

type UpdateVisaApplicationStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending processing approved rejected"`
}