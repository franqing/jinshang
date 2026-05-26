package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/model"
	"logic-grpc-service/internal/ossutil"
	pb "logic-grpc-service/pkg/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type CandidateService struct {
	pb.UnimplementedCandidateServiceServer
	D   *dao.DAO
	OSS *ossutil.OSSClient
}

func NewCandidateService(d *dao.DAO, o *ossutil.OSSClient) *CandidateService {
	return &CandidateService{D: d, OSS: o}
}

func (s *CandidateService) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.ProfileResponse, error) {
	if err := assertCandidate(s.D, req.GetUserId()); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.GetName()) == "" {
		return nil, status.Error(codes.InvalidArgument, "姓名不能为空")
	}
	if strings.TrimSpace(req.GetPhone()) == "" {
		return nil, status.Error(codes.InvalidArgument, "联系电话不能为空")
	}

	var p model.CandidateProfile
	err := s.D.DB.Where("user_id = ?", req.GetUserId()).First(&p).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	p.UserID = req.GetUserId()
	p.Name = req.GetName()
	p.Phone = req.GetPhone()
	p.Education = req.GetEducation()
	p.School = req.GetSchool()
	p.Experience = req.GetExperience()
	p.Skills = req.GetSkills()

	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := s.D.DB.Create(&p).Error; err != nil {
			return nil, status.Errorf(codes.Internal, "%v", err)
		}
	} else {
		if err := s.D.DB.Save(&p).Error; err != nil {
			return nil, status.Errorf(codes.Internal, "%v", err)
		}
	}
	return &pb.ProfileResponse{Profile: toProfilePB(&p)}, nil
}

func (s *CandidateService) GetProfile(ctx context.Context, req *pb.ProfileRequest) (*pb.ProfileResponse, error) {
	var p model.CandidateProfile
	err := s.D.DB.Where("user_id = ?", req.GetUserId()).First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &pb.ProfileResponse{Profile: &pb.CandidateProfile{UserId: req.GetUserId()}}, nil
		}
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.ProfileResponse{Profile: toProfilePB(&p)}, nil
}

func (s *CandidateService) GetResumeUploadURL(ctx context.Context, req *pb.ResumeUploadURLRequest) (*pb.ResumeUploadURLResponse, error) {
	if err := assertCandidate(s.D, req.GetUserId()); err != nil {
		return nil, err
	}
	key, err := s.OSS.BuildResumeKey(req.GetUserId(), req.GetFilename())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	url, exp, err := s.OSS.SignUploadURL(key, req.GetContentType())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "签名失败: %v", err)
	}
	return &pb.ResumeUploadURLResponse{
		UploadUrl: url,
		ObjectKey: key,
		Method:    "PUT",
		ExpiresAt: exp.Unix(),
	}, nil
}

func (s *CandidateService) ConfirmResume(ctx context.Context, req *pb.ResumeConfirmRequest) (*pb.ProfileResponse, error) {
	if err := assertCandidate(s.D, req.GetUserId()); err != nil {
		return nil, err
	}
	if req.GetObjectKey() == "" {
		return nil, status.Error(codes.InvalidArgument, "缺少 object_key")
	}
	// 校验 key 必须命中本人前缀
	expectedPrefix := s.OSS.Cfg().ResumePrefix + "user-"
	if !strings.HasPrefix(req.GetObjectKey(), expectedPrefix) {
		return nil, status.Error(codes.PermissionDenied, "非法 object_key")
	}

	var p model.CandidateProfile
	err := s.D.DB.Where("user_id = ?", req.GetUserId()).First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			p = model.CandidateProfile{UserID: req.GetUserId()}
			if e := s.D.DB.Create(&p).Error; e != nil {
				return nil, status.Errorf(codes.Internal, "%v", e)
			}
		} else {
			return nil, status.Errorf(codes.Internal, "%v", err)
		}
	}
	p.ResumeObjectKey = req.GetObjectKey()
	p.ResumeFilename = req.GetFilename()
	p.ResumeUploadedAt = time.Now()
	if err := s.D.DB.Save(&p).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.ProfileResponse{Profile: toProfilePB(&p)}, nil
}

func (s *CandidateService) GetResumeDownloadURL(ctx context.Context, req *pb.ResumeDownloadURLRequest) (*pb.ResumeDownloadURLResponse, error) {
	role := req.GetViewerRole()
	if role != "hr" && req.GetUserId() != req.GetCandidateId() {
		return nil, status.Error(codes.PermissionDenied, "无权下载他人简历")
	}
	var p model.CandidateProfile
	if err := s.D.DB.Where("user_id = ?", req.GetCandidateId()).First(&p).Error; err != nil {
		return nil, status.Error(codes.NotFound, "候选人档案不存在")
	}
	if p.ResumeObjectKey == "" {
		return nil, status.Error(codes.NotFound, "尚未上传简历")
	}
	url, exp, err := s.OSS.SignDownloadURL(p.ResumeObjectKey)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.ResumeDownloadURLResponse{
		DownloadUrl: url,
		ExpiresAt:   exp.Unix(),
	}, nil
}

func toProfilePB(p *model.CandidateProfile) *pb.CandidateProfile {
	var uploaded int64
	if !p.ResumeUploadedAt.IsZero() {
		uploaded = p.ResumeUploadedAt.Unix()
	}
	return &pb.CandidateProfile{
		UserId:           p.UserID,
		Name:             p.Name,
		Phone:            p.Phone,
		Education:        p.Education,
		School:           p.School,
		Experience:       p.Experience,
		Skills:           p.Skills,
		ResumeUrl:        p.ResumeObjectKey,
		ResumeFilename:   p.ResumeFilename,
		ResumeUploadedAt: uploaded,
	}
}

func assertCandidate(d *dao.DAO, uid int64) error {
	if uid == 0 {
		return status.Error(codes.Unauthenticated, "未登录")
	}
	var u model.User
	if err := d.DB.First(&u, uid).Error; err != nil {
		return status.Error(codes.PermissionDenied, "用户不存在")
	}
	if u.Role != "candidate" {
		return status.Error(codes.PermissionDenied, "仅候选人可操作")
	}
	return nil
}
