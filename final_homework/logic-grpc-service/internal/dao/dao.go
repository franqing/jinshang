package dao

import (
	"fmt"

	"logic-grpc-service/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DAO 封装 GORM 实例，所有 service 共享。
type DAO struct {
	DB *gorm.DB
}

func New(dsn string) (*DAO, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect mysql: %w", err)
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.CandidateProfile{},
		&model.Job{},
		&model.Application{},
		&model.ChatMessage{},
	); err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}
	return &DAO{DB: db}, nil
}
