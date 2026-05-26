package service

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/model"
	pb "logic-grpc-service/pkg/pb"

	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

var usernameRE = regexp.MustCompile(`^[A-Za-z0-9_]{3,32}$`)

type AuthService struct {
	pb.UnimplementedAuthServiceServer
	D *dao.DAO
}

func NewAuthService(d *dao.DAO) *AuthService { return &AuthService{D: d} }

func (s *AuthService) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.AuthResponse, error) {
	username := strings.TrimSpace(req.GetUsername())
	password := req.GetPassword()
	role := strings.ToLower(strings.TrimSpace(req.GetRole()))

	if !usernameRE.MatchString(username) {
		return nil, status.Error(codes.InvalidArgument, "用户名须为 3-32 位字母数字下划线")
	}
	if len(password) < 6 || len(password) > 64 {
		return nil, status.Error(codes.InvalidArgument, "密码长度需 6-64 位")
	}
	if role != "hr" && role != "candidate" {
		return nil, status.Error(codes.InvalidArgument, "role 必须为 hr 或 candidate")
	}

	var exist model.User
	err := s.D.DB.Where("username = ?", username).First(&exist).Error
	if err == nil {
		return nil, status.Error(codes.AlreadyExists, "用户名已存在")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Errorf(codes.Internal, "查询失败: %v", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "密码加密失败: %v", err)
	}

	u := &model.User{
		Username: username,
		Password: string(hash),
		Role:     role,
	}
	if err := s.D.DB.Create(u).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "创建用户失败: %v", err)
	}

	if role == "candidate" {
		profile := &model.CandidateProfile{UserID: u.ID}
		if err := s.D.DB.Create(profile).Error; err != nil {
			return nil, status.Errorf(codes.Internal, "创建候选人档案失败: %v", err)
		}
	}

	return &pb.AuthResponse{User: toUserInfo(u)}, nil
}

func (s *AuthService) Login(ctx context.Context, req *pb.LoginRequest) (*pb.AuthResponse, error) {
	username := strings.TrimSpace(req.GetUsername())
	password := req.GetPassword()

	var u model.User
	if err := s.D.DB.Where("username = ?", username).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.Unauthenticated, "用户名或密码错误")
		}
		return nil, status.Errorf(codes.Internal, "查询失败: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return nil, status.Error(codes.Unauthenticated, "用户名或密码错误")
	}
	return &pb.AuthResponse{User: toUserInfo(&u)}, nil
}

func (s *AuthService) GetUser(ctx context.Context, req *pb.ProfileRequest) (*pb.AuthResponse, error) {
	var u model.User
	if err := s.D.DB.First(&u, req.GetUserId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "用户不存在")
		}
		return nil, status.Errorf(codes.Internal, "查询失败: %v", err)
	}
	return &pb.AuthResponse{User: toUserInfo(&u)}, nil
}

func toUserInfo(u *model.User) *pb.UserInfo {
	return &pb.UserInfo{
		Id:        u.ID,
		Username:  u.Username,
		Role:      u.Role,
		CreatedAt: u.CreatedAt.Unix(),
	}
}
