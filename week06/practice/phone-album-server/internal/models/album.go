package models

import "time"

type Album struct {
	ID          uint      `gorm:"primaryKey"                   json:"id"`
	UserID      uint      `gorm:"index;not null"               json:"user_id"`
	Name        string    `gorm:"size:128;not null"            json:"name"`
	Description string    `gorm:"size:512"                     json:"description"`
	IsPublic    bool      `gorm:"index;default:false"          json:"is_public"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Preload 用，公开广场会一起返回创建者
	User User `gorm:"foreignKey:UserID;references:ID" json:"-"`
}

func (Album) TableName() string {
	return "albums"
}
