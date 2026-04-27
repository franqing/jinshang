package database

import (
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"phone-album-server/internal/config"
	"phone-album-server/internal/models"
)

var db *gorm.DB

func Init() *gorm.DB {
	cfg := config.Get()

	gdb, err := gorm.Open(sqlite.Open(cfg.DBPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatalf("failed to open sqlite at %s: %v", cfg.DBPath, err)
	}

	if err := gdb.AutoMigrate(&models.User{}, &models.Album{}, &models.Photo{}); err != nil {
		log.Fatalf("failed to auto-migrate: %v", err)
	}

	db = gdb
	log.Printf("database ready: %s", cfg.DBPath)
	return db
}

func DB() *gorm.DB {
	return db
}
