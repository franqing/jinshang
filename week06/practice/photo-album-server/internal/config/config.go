package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port           string
	JWTSecret      string
	JWTExpire      time.Duration
	DBPath         string
	UploadDir      string
	AvatarMaxSize  int64
	PhotoMaxSize   int64
}

var cfg *Config

func Load() *Config {
	if cfg != nil {
		return cfg
	}
	cfg = &Config{
		Port:          getEnv("PORT", "8080"),
		JWTSecret:     getEnv("JWT_SECRET", "phone-album-secret-change-me"),
		JWTExpire:     24 * time.Hour,
		DBPath:        getEnv("DB_PATH", "album.db"),
		UploadDir:     getEnv("UPLOAD_DIR", "uploads"),
		AvatarMaxSize: getEnvInt64("AVATAR_MAX_SIZE", 5*1024*1024),
		PhotoMaxSize:  getEnvInt64("PHOTO_MAX_SIZE", 10*1024*1024),
	}
	return cfg
}

func Get() *Config {
	if cfg == nil {
		return Load()
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}
