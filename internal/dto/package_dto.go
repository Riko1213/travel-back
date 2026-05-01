package dto

type CreatePackageRequest struct {
	TitleMN       string   `json:"title_mn" binding:"required"`
	TitleEN       string   `json:"title_en" binding:"required"`
	TitleJA       string   `json:"title_ja" binding:"required"`
	DescriptionMN string   `json:"description_mn" binding:"required"`
	DescriptionEN string   `json:"description_en" binding:"required"`
	DescriptionJA string   `json:"description_ja" binding:"required"`
	DurationDays  int      `json:"duration_days" binding:"required"`
	Price         int64    `json:"price" binding:"required"`
	Destination   string   `json:"destination" binding:"required"`
	StartDate     string   `json:"start_date" binding:"required"`
	EndDate       string   `json:"end_date" binding:"required"`
	IncludedMN    []string `json:"included_mn"`
	IncludedEN    []string `json:"included_en"`
	IncludedJA    []string `json:"included_ja"`
}

type UpdatePackageRequest struct {
	TitleMN       string   `json:"title_mn" binding:"required"`
	TitleEN       string   `json:"title_en" binding:"required"`
	TitleJA       string   `json:"title_ja" binding:"required"`
	DescriptionMN string   `json:"description_mn" binding:"required"`
	DescriptionEN string   `json:"description_en" binding:"required"`
	DescriptionJA string   `json:"description_ja" binding:"required"`
	DurationDays  int      `json:"duration_days" binding:"required"`
	Price         int64    `json:"price" binding:"required"`
	Destination   string   `json:"destination" binding:"required"`
	StartDate     string   `json:"start_date" binding:"required"`
	EndDate       string   `json:"end_date" binding:"required"`
	IncludedMN    []string `json:"included_mn"`
	IncludedEN    []string `json:"included_en"`
	IncludedJA    []string `json:"included_ja"`
}

type UpdatePackageActiveRequest struct {
	Active *bool `json:"active" binding:"required"`
}