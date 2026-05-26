package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/model"
	pb "logic-grpc-service/pkg/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type ApplicationService struct {
	pb.UnimplementedApplicationServiceServer
	D *dao.DAO
}

func NewApplicationService(d *dao.DAO) *ApplicationService { return &ApplicationService{D: d} }

func (s *ApplicationService) Apply(ctx context.Context, req *pb.ApplyRequest) (*pb.Empty, error) {
	if err := assertCandidate(s.D, req.GetCandidateId()); err != nil {
		return nil, err
	}
	var job model.Job
	if err := s.D.DB.First(&job, req.GetJobId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "岗位不存在")
		}
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	if job.Status != "active" {
		return nil, status.Error(codes.FailedPrecondition, "该岗位已下架")
	}

	// 投递前置：必须填好结构化档案 + 简历
	var p model.CandidateProfile
	if err := s.D.DB.Where("user_id = ?", req.GetCandidateId()).First(&p).Error; err != nil {
		return nil, status.Error(codes.FailedPrecondition, "请先完善个人资料")
	}
	if strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Phone) == "" {
		return nil, status.Error(codes.FailedPrecondition, "请先填写姓名与联系电话")
	}
	if p.ResumeObjectKey == "" {
		return nil, status.Error(codes.FailedPrecondition, "请先上传合规简历")
	}

	// 防重复投递
	var cnt int64
	s.D.DB.Model(&model.Application{}).
		Where("job_id = ? AND candidate_id = ?", req.GetJobId(), req.GetCandidateId()).
		Count(&cnt)
	if cnt > 0 {
		return nil, status.Error(codes.AlreadyExists, "已投递过该岗位")
	}

	app := &model.Application{
		JobID:       req.GetJobId(),
		CandidateID: req.GetCandidateId(),
		Status:      "submitted",
		AppliedAt:   time.Now(),
	}
	if err := s.D.DB.Create(app).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "投递失败: %v", err)
	}
	return &pb.Empty{}, nil
}

func (s *ApplicationService) ListApplications(ctx context.Context, req *pb.ListApplicationsRequest) (*pb.ListApplicationsResponse, error) {
	if err := assertHR(s.D, req.GetHrId()); err != nil {
		return nil, err
	}
	page := int(req.GetPage())
	size := int(req.GetPageSize())
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 10
	}

	// 拿到该 HR 的全部 jobIDs，限制可见范围
	var jobIDs []int64
	if err := s.D.DB.Model(&model.Job{}).Where("hr_id = ?", req.GetHrId()).Pluck("id", &jobIDs).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	if len(jobIDs) == 0 {
		return &pb.ListApplicationsResponse{}, nil
	}

	q := s.D.DB.Model(&model.Application{}).Where("job_id IN ?", jobIDs)
	if req.GetJobId() > 0 {
		hit := false
		for _, id := range jobIDs {
			if id == req.GetJobId() {
				hit = true
				break
			}
		}
		if !hit {
			return nil, status.Error(codes.PermissionDenied, "无权查看该岗位")
		}
		q = q.Where("job_id = ?", req.GetJobId())
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	var apps []model.Application
	if err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&apps).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	resp := &pb.ListApplicationsResponse{Total: total}
	for i := range apps {
		resp.Applications = append(resp.Applications, s.toApplicationPB(&apps[i]))
	}
	return resp, nil
}

func (s *ApplicationService) MyApplications(ctx context.Context, req *pb.MyApplicationsRequest) (*pb.ListApplicationsResponse, error) {
	if err := assertCandidate(s.D, req.GetCandidateId()); err != nil {
		return nil, err
	}
	var apps []model.Application
	if err := s.D.DB.Where("candidate_id = ?", req.GetCandidateId()).Order("id DESC").Find(&apps).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	resp := &pb.ListApplicationsResponse{Total: int64(len(apps))}
	for i := range apps {
		resp.Applications = append(resp.Applications, s.toApplicationPB(&apps[i]))
	}
	return resp, nil
}

func (s *ApplicationService) toApplicationPB(a *model.Application) *pb.Application {
	var job model.Job
	s.D.DB.Select("id", "title").First(&job, a.JobID)

	var p model.CandidateProfile
	s.D.DB.Where("user_id = ?", a.CandidateID).First(&p)

	return &pb.Application{
		Id:                 a.ID,
		JobId:              a.JobID,
		JobTitle:           job.Title,
		CandidateId:       a.CandidateID,
		CandidateName:      p.Name,
		CandidatePhone:     p.Phone,
		CandidateEducation: p.Education,
		CandidateSchool:    p.School,
		CandidateSkills:    p.Skills,
		ResumeObjectKey:    p.ResumeObjectKey,
		ResumeFilename:     p.ResumeFilename,
		AppliedAt:          a.AppliedAt.Unix(),
	}
}
