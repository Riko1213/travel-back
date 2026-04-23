package model

import (
	"time"
)

type Booking struct {
	ID                uint           `gorm:"primaryKey" json:"id"`
	UserID            uint           `gorm:"column:user_id;not null;index" json:"user_id"`
	PackageID         uint           `gorm:"column:package_id;not null;index" json:"package_id"`
	TravelDate        time.Time      `gorm:"column:travel_date;type:date;not null" json:"travel_date"`
	NumTravelers      int            `gorm:"column:num_travelers;not null" json:"num_travelers"`
	TotalAmount       int64          `gorm:"column:total_amount;not null" json:"total_amount"`
	Status            string         `gorm:"column:status;type:text;not null;default:'pending'" json:"status"`
	PaymentStatus     string         `gorm:"column:payment_status;type:text;not null;default:'pending'" json:"payment_status"`
	PaymentMethod     *string        `gorm:"column:payment_method;type:text" json:"payment_method,omitempty"`
	PaymentNote       *string        `gorm:"column:payment_note;type:text" json:"payment_note,omitempty"`
	PaymentVerifiedAt *time.Time     `gorm:"column:payment_verified_at" json:"payment_verified_at,omitempty"`
	PaymentVerifiedBy *uint          `gorm:"column:payment_verified_by" json:"payment_verified_by,omitempty"`
	CreatedAt         time.Time      `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt         time.Time      `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`

	User               User          `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	Package            TravelPackage `gorm:"foreignKey:PackageID;references:ID" json:"package,omitempty"`
	VerifiedByUser     *User         `gorm:"foreignKey:PaymentVerifiedBy;references:ID" json:"verified_by_user,omitempty"`
}

func (Booking) TableName() string {
	return "booking"
}