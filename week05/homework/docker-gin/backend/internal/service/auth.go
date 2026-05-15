package service

import (
	"errors"

	"github.com/fanguanqin/wordbook/internal/config"
	"github.com/fanguanqin/wordbook/internal/model"
	"github.com/fanguanqin/wordbook/internal/pkg/jwtutil"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewAuthService(db *gorm.DB, cfg *config.Config) *AuthService {
	return &AuthService{db: db, cfg: cfg}
}

func (s *AuthService) Register(username, password string) error {
	if username == "" || len(username) > 64 || password == "" || len(password) < 6 {
		return errors.New("用户名或密码格式不正确")
	}
	var cnt int64
	if err := s.db.Model(&model.User{}).Where("username = ?", username).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return errors.New("用户名已存在")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u := model.User{Username: username, PasswordHash: string(hash)}
	return s.db.Create(&u).Error
}

func (s *AuthService) Login(username, password string) (token string, userID uint64, err error) {
	var u model.User
	if err := s.db.Where("username = ?", username).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", 0, errors.New("用户名或密码错误")
		}
		return "", 0, err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return "", 0, errors.New("用户名或密码错误")
	}
	tok, err := jwtutil.Sign(u.ID, s.cfg.JWTSecret, s.cfg.JWTExpireHours)
	if err != nil {
		return "", 0, err
	}
	return tok, u.ID, nil
}
