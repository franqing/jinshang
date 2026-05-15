package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Port string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	JWTSecret     string
	JWTExpireHours int

	DeepSeekAPIKey  string
	DeepSeekBaseURL string

	DashScopeAPIKey  string
	DashScopeBaseURL string

	AITimeout time.Duration
}

func Load() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	_ = viper.ReadInConfig()

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	setDefaults()

	cfg := &Config{
		Port:             viper.GetString("PORT"),
		DBHost:           viper.GetString("DB_HOST"),
		DBPort:           viper.GetString("DB_PORT"),
		DBUser:           viper.GetString("DB_USER"),
		DBPassword:       viper.GetString("DB_PASSWORD"),
		DBName:           viper.GetString("DB_NAME"),
		JWTSecret:        viper.GetString("JWT_SECRET"),
		JWTExpireHours:   viper.GetInt("JWT_EXPIRE_HOURS"),
		DeepSeekAPIKey:   viper.GetString("DEEPSEEK_API_KEY"),
		DeepSeekBaseURL:  viper.GetString("DEEPSEEK_BASE_URL"),
		DashScopeAPIKey:  viper.GetString("DASHSCOPE_API_KEY"),
		DashScopeBaseURL: viper.GetString("DASHSCOPE_BASE_URL"),
		AITimeout:        time.Duration(viper.GetInt("AI_TIMEOUT_SECONDS")) * time.Second,
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.DBPort == "" {
		cfg.DBPort = "3306"
	}
	if cfg.JWTExpireHours <= 0 {
		cfg.JWTExpireHours = 72
	}
	if cfg.DeepSeekBaseURL == "" {
		cfg.DeepSeekBaseURL = "https://api.deepseek.com"
	}
	if cfg.DashScopeBaseURL == "" {
		cfg.DashScopeBaseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
	}
	sec := viper.GetInt("AI_TIMEOUT_SECONDS")
	if sec <= 0 {
		sec = 30
	}
	cfg.AITimeout = time.Duration(sec) * time.Second

	if cfg.JWTSecret == "" || cfg.JWTSecret == "change-me-in-production-please" {
		// 允许开发占位，生产必须在环境中覆盖
	}

	return cfg, cfg.validate()
}

func setDefaults() {
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("DB_PORT", "3306")
	viper.SetDefault("JWT_EXPIRE_HOURS", 72)
	viper.SetDefault("DEEPSEEK_BASE_URL", "https://api.deepseek.com")
	viper.SetDefault("DASHSCOPE_BASE_URL", "https://dashscope.aliyuncs.com/compatible-mode/v1")
	viper.SetDefault("AI_TIMEOUT_SECONDS", 30)
}

func (c *Config) validate() error {
	if c.DBHost == "" || c.DBUser == "" || c.DBName == "" {
		return fmt.Errorf("数据库配置不完整：DB_HOST / DB_USER / DB_NAME 必填")
	}
	if c.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET 不能为空")
	}
	return nil
}

func (c *Config) DSN() string {
	// 使用东八区解析 DATETIME，避免容器内 loc=Local 为 UTC 时与北京时间相差 8 小时
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Asia%%2FShanghai",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}
