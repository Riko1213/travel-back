package model

import (
	"time"

	"github.com/lib/pq"
)

type VisaGroup struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	VisaID    uint           `gorm:"column:visa_id;not null;index" json:"visa_id"`
	NameMN    string         `gorm:"column:name_mn;type:text;not null" json:"name_mn"`
	NameEN    string         `gorm:"column:name_en;type:text;not null" json:"name_en"`
	NameJA    string         `gorm:"column:name_ja;type:text;not null" json:"name_ja"`
	DocsMN    pq.StringArray `gorm:"column:docs_mn;type:text[]" json:"docs_mn"`
	DocsEN    pq.StringArray `gorm:"column:docs_en;type:text[]" json:"docs_en"`
	DocsJA    pq.StringArray `gorm:"column:docs_ja;type:text[]" json:"docs_ja"`
	CreatedAt time.Time      `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`

	Visa Visa `gorm:"foreignKey:VisaID;references:ID" json:"visa,omitempty"`
}

func (VisaGroup) TableName() string {
	return "visa_groups"
}