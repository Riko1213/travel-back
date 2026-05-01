package model

import (
	"time"
)

type PackageHistory struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	PackageID	   uint           `gorm:"column:package_id;not null;index" json:"package_id"`
	StartDate 		time.Time 	   `gorm:"column:start_date;type:date;not null" json:"start_date"`
	EndDate   		time.Time 	   `gorm:"column:end_date;type:date;not null" json:"end_date"`
	TouristCount    int            `gorm:"column:tourist_count;not null" json:"tourist_count"`
	CreatedAt       time.Time      `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`

	Package          TravelPackage `gorm:"foreignKey:PackageID;references:ID" json:"package,omitempty"`
}

func (PackageHistory) TableName() string {
	return "packages_history"
}