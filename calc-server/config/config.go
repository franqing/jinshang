package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ReportURL  string
	ResultsDir string
	Port       string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("未找到 .env 文件，使用环境变量")
	}

	cfg := &Config{
		ReportURL:  os.Getenv("REPORT_URL"),
		ResultsDir: "./results",
		Port:       "8080",
	}

	if cfg.ReportURL == "" {
		log.Println("警告: REPORT_URL 未配置")
	}

	return cfg
}
