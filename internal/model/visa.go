package model

import (
	"time"
)

type Visa struct {
	ID            uint        `gorm:"primaryKey" json:"id"`
	LabelMN       string      `gorm:"column:label_mn;type:text;not null" json:"label_mn"`
	LabelEN       string      `gorm:"column:label_en;type:text;not null" json:"label_en"`
	LabelJA       string      `gorm:"column:label_ja;type:text;not null" json:"label_ja"`
	DescriptionMN string      `gorm:"column:description_mn;type:text;not null" json:"description_mn"`
	DescriptionEN string      `gorm:"column:description_en;type:text;not null" json:"description_en"`
	DescriptionJA string      `gorm:"column:description_ja;type:text;not null" json:"description_ja"`
	Duration      string      `gorm:"column:duration;type:text;not null" json:"duration"`
	ProcessingMN  string      `gorm:"column:processing_mn;type:text;not null" json:"processing_mn"`
	ProcessingEN  string      `gorm:"column:processing_en;type:text;not null" json:"processing_en"`
	ProcessingJA  string      `gorm:"column:processing_ja;type:text;not null" json:"processing_ja"`
	ImageURL        *string        `gorm:"column:image_url;type:text" json:"image_url,omitempty"`
	PublicID        *string        `gorm:"column:public_id;type:text" json:"public_id,omitempty"`
	CreatedAt     time.Time   `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt     time.Time   `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`

	VisaGroups []VisaGroup `gorm:"foreignKey:VisaID" json:"visa_groups,omitempty"`
}

func (Visa) TableName() string {
	return "visas"
}