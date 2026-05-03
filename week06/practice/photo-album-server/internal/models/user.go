package models

import "time"

type User struct {
	ID           uint      `gorm:"primaryKey"            json:"id"`
	Username     string    `gorm:"uniqueIndex;size:64;not null" json:"username"`
	PasswordHash string    `gorm:"not null"              json:"-"`
	AvatarURL    string    `gorm:"size:256"              json:"avatar_url"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}
