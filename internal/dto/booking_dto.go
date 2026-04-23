package dto

type CreateBookingRequest struct {
	PackageID string `json:"package_id" binding:"required"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}
