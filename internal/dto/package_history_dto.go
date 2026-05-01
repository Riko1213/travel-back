package dto

type CreatePackageHistoryRequest struct {
	StartDate    string `json:"start_date" binding:"required"`
	EndDate      string `json:"end_date" binding:"required"`
	TouristCount int    `json:"tourist_count" binding:"required"`
}
type UpdatePackageHistoryRequest struct {
	StartDate    string `json:"start_date" binding:"required"`
	EndDate      string `json:"end_date" binding:"required"`
	TouristCount int    `json:"tourist_count" binding:"required"`
}