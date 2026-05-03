package models

import "time"

type Photo struct {
	ID           uint      `gorm:"primaryKey"            json:"id"`
	AlbumID      uint      `gorm:"index;not null"        json:"album_id"`
	UserID       uint      `gorm:"index;not null"        json:"user_id"`
	FilePath     string    `gorm:"size:512;not null"     json:"file_path"`
	OriginalName string    `gorm:"size:256"              json:"original_name"`
	Size         int64     `json:"size"`
	CreatedAt    time.Time `json:"created_at"`
}

func (Photo) TableName() string {
	return "photos"
}
