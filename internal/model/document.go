package model

import (
	"time"
)
type Document struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"column:user_id;not null;index" json:"user_id"`
	Name 	*string        `gorm:"column:name;type:text" json:"name,omitempty"`
	URL       string         `gorm:"column:url;type:text;not null" json:"url"`
	Type      string         `gorm:"column:type;type:text;not null" json:"type"`
	PublicID  string        `gorm:"column:public_id;type:text;not null" json:"public_id"`
	CreatedAt time.Time      `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`

	User User `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
}
func (Document) TableName() string {
	return "documents"
}