package dto

type CreateVisaRequest struct {
	LabelMN       string `json:"label_mn" binding:"required"`
	LabelEN       string `json:"label_en" binding:"required"`
	LabelJA       string `json:"label_ja" binding:"required"`
	DescriptionMN string `json:"description_mn" binding:"required"`
	DescriptionEN string `json:"description_en" binding:"required"`
	DescriptionJA string `json:"description_ja" binding:"required"`
	Duration      string `json:"duration" binding:"required"`
	ProcessingMN  string `json:"processing_mn" binding:"required"`
	ProcessingEN  string `json:"processing_en" binding:"required"`
	ProcessingJA  string `json:"processing_ja" binding:"required"`
}
type UpdateVisaRequest struct {
	LabelMN       string `json:"label_mn" binding:"required"`
	LabelEN       string `json:"label_en" binding:"required"`
	LabelJA       string `json:"label_ja" binding:"required"`
	DescriptionMN string `json:"description_mn" binding:"required"`
	DescriptionEN string `json:"description_en" binding:"required"`
	DescriptionJA string `json:"description_ja" binding:"required"`
	Duration      string `json:"duration" binding:"required"`
	ProcessingMN  string `json:"processing_mn" binding:"required"`
	ProcessingEN  string `json:"processing_en" binding:"required"`
	ProcessingJA  string `json:"processing_ja" binding:"required"`
}