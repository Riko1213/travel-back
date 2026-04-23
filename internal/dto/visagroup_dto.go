package dto

type CreateVisaGroupRequest struct {
	VisaID string   `json:"visa_id" binding:"required"`
	NameMN string   `json:"name_mn" binding:"required"`
	NameEN string   `json:"name_en" binding:"required"`
	NameJA string   `json:"name_ja" binding:"required"`
	DocsMN []string `json:"docs_mn"`
	DocsEN []string `json:"docs_en"`
	DocsJA []string `json:"docs_ja"`
}

type UpdateVisaGroupRequest struct {
	VisaID int64    `json:"visa_id" binding:"required"`
	NameMN string   `json:"name_mn" binding:"required"`
	NameEN string   `json:"name_en" binding:"required"`
	NameJA string   `json:"name_ja" binding:"required"`
	DocsMN []string `json:"docs_mn"`
	DocsEN []string `json:"docs_en"`
	DocsJA []string `json:"docs_ja"`
}