package model

import (
	"time"

	"github.com/lib/pq"
)

type TravelPackage struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	TitleMN         string         `gorm:"column:title_mn;type:text;not null" json:"title_mn"`
	TitleEN         string         `gorm:"column:title_en;type:text;not null" json:"title_en"`
	TitleJA         string         `gorm:"column:title_ja;type:text;not null" json:"title_ja"`
	DescriptionMN   *string        `gorm:"column:description_mn;type:text" json:"description_mn,omitempty"`
	DescriptionEN   *string        `gorm:"column:description_en;type:text" json:"description_en,omitempty"`
	DescriptionJA   *string        `gorm:"column:description_ja;type:text" json:"description_ja,omitempty"`
	DurationDays    int            `gorm:"column:duration_days;not null" json:"duration_days"`
	DurationNight   int            `gorm:"column:duration_night;" json:"duration_night"`
	Price           int64          `gorm:"column:price;not null" json:"price"`
	Currency        string         `gorm:"column:currency;type:text;default:'MNT'" json:"currency"`
	ImageURL        *string        `gorm:"column:image_url;type:text" json:"image_url,omitempty"`
	PublicID        *string        `gorm:"column:public_id;type:text" json:"public_id,omitempty"`
	Destination     string         `gorm:"column:destination;type:text;not null" json:"destination"`
	IncludedMN      pq.StringArray `gorm:"column:included_mn;type:text[]" json:"included_mn"`
	IncludedEN      pq.StringArray `gorm:"column:included_en;type:text[]" json:"included_en"`
	IncludedJA      pq.StringArray `gorm:"column:included_ja;type:text[]" json:"included_ja"`
	IsActive        bool           `gorm:"column:is_active;not null;default:true" json:"is_active"`
	StartDate 		time.Time 	   `gorm:"column:start_date;type:date;not null" json:"start_date"`
	EndDate   		time.Time 	   `gorm:"column:end_date;type:date;not null" json:"end_date"`
	CreatedAt       time.Time      `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`

	Bookings []Booking `gorm:"foreignKey:PackageID" json:"bookings,omitempty"`
}

func (TravelPackage) TableName() string {
	return "packages"
}