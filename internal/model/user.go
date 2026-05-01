package model

import (
	"time"
)

type User struct {
	ID              int64     `gorm:"primaryKey" json:"id"`
	PhoneNumber     string         `gorm:"column:phone_number;type:text;not null;unique" json:"phone_number"`
	FullName        string         `gorm:"column:full_name;type:text;not null" json:"full_name"`
	RegisterNumber  *string        `gorm:"column:register_number;type:text;unique" json:"register_number,omitempty"`
	PasswordHash    string         `gorm:"column:password_hash;type:text;not null" json:"-"`
	Role            string         `gorm:"column:role;type:text;not null;default:'user'" json:"role"`
	PassportPhotoURL *string       `gorm:"column:passport_photo_url;type:text" json:"passport_photo_url,omitempty"`
	PublicID        *string        `gorm:"column:public_id;type:text" json:"public_id,omitempty"`
	CreatedAt       time.Time      `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`

	Documents []Document `gorm:"foreignKey:UserID" json:"documents,omitempty"`
	Bookings  []Booking  `gorm:"foreignKey:UserID" json:"bookings,omitempty"`
}

func (User) TableName() string {
	return "users"
}