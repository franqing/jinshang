package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type ServerConfig struct {
	GRPCAddr string `yaml:"grpc_addr"`
}

type MySQLConfig struct {
	DSN string `yaml:"dsn"`
}

type JWTConfig struct {
	Secret      string `yaml:"secret"`
	ExpireHours int    `yaml:"expire_hours"`
}

type OSSConfig struct {
	Endpoint              string `yaml:"endpoint"`
	Region                string `yaml:"region"`
	Bucket                string `yaml:"bucket"`
	AccessKeyID           string `yaml:"access_key_id"`
	AccessKeySecret       string `yaml:"access_key_secret"`
	ResumePrefix          string `yaml:"resume_prefix"`
	UploadExpireSeconds   int    `yaml:"upload_expire_seconds"`
	DownloadExpireSeconds int    `yaml:"download_expire_seconds"`
}

type AIConfig struct {
	BaseURL        string `yaml:"base_url"`
	APIKey         string `yaml:"api_key"`
	Model          string `yaml:"model"`
	TimeoutSeconds int    `yaml:"timeout_seconds"`
}

type Config struct {
	Server ServerConfig `yaml:"server"`
	MySQL  MySQLConfig  `yaml:"mysql"`
	JWT    JWTConfig    `yaml:"jwt"`
	OSS    OSSConfig    `yaml:"oss"`
	AI     AIConfig     `yaml:"ai"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	if cfg.OSS.ResumePrefix == "" {
		cfg.OSS.ResumePrefix = "resumes/"
	}
	if cfg.OSS.UploadExpireSeconds <= 0 {
		cfg.OSS.UploadExpireSeconds = 900
	}
	if cfg.OSS.DownloadExpireSeconds <= 0 {
		cfg.OSS.DownloadExpireSeconds = 600
	}
	if cfg.AI.TimeoutSeconds <= 0 {
		cfg.AI.TimeoutSeconds = 60
	}
	return cfg, nil
}
