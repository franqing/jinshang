package model

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type UserWord struct {
	ID          uint64         `gorm:"column:id;primaryKey"`
	UserID      uint64         `gorm:"column:user_id;uniqueIndex:uniq_user_word,priority:1;index:idx_user_list,priority:1"`
	Word        string         `gorm:"column:word;size:128;uniqueIndex:uniq_user_word,priority:2"`
	Definition  string         `gorm:"column:definition;type:text"`
	Examples    datatypes.JSON `gorm:"column:examples;type:json"`
	AiProvider  string         `gorm:"column:ai_provider;size:32"`
	CreatedAt   time.Time      `gorm:"column:created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index:idx_user_list,priority:2"`
}

func (UserWord) TableName() string {
	return "user_words"
}
