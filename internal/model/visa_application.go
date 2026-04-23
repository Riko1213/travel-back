package model

import (
	"time"
)

type VisaApplication struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	UserID         uint       `gorm:"column:user_id;not null;index" json:"user_id"`
	VisaID         uint       `gorm:"column:visa_id;not null;index" json:"visa_id"`
	VisaGroupID    uint       `gorm:"column:visa_group_id;not null;index" json:"visa_group_id"`
	Status         string     `gorm:"column:status;type:text;not null;default:pending" json:"status"`
	FullName       *string    `gorm:"column:full_name;type:text" json:"full_name"`
	PassportNumber string     `gorm:"column:passport_number;type:text;not null" json:"passport_number"`
	BirthDate      *time.Time `gorm:"column:birth_date;type:date" json:"birth_date"`
	PhoneNumber    *string    `gorm:"column:phone_number;type:text" json:"phone_number"`
	TravelDate     *time.Time `gorm:"column:travel_date;type:date" json:"travel_date"`
	Notes          *string    `gorm:"column:notes;type:text" json:"notes"`
	CreatedAt      time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`

	User      User      `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	Visa      Visa      `gorm:"foreignKey:VisaID;references:ID" json:"visa,omitempty"`
	VisaGroup VisaGroup `gorm:"foreignKey:VisaGroupID;references:ID" json:"visa_group,omitempty"`
}

func (VisaApplication) TableName() string {
	return "visa_applications"
}