package service

import (
	"context"
	"errors"
	"strings"

	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/model"
	pb "logic-grpc-service/pkg/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type JobService struct {
	pb.UnimplementedJobServiceServer
	D *dao.DAO
}

func NewJobService(d *dao.DAO) *JobService { return &JobService{D: d} }

func (s *JobService) CreateJob(ctx context.Context, req *pb.CreateJobRequest) (*pb.JobResponse, error) {
	if err := assertHR(s.D, req.GetHrId()); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.GetTitle()) == "" {
		return nil, status.Error(codes.InvalidArgument, "岗位标题不能为空")
	}
	job := &model.Job{
		HRID:         req.GetHrId(),
		Title:        strings.TrimSpace(req.GetTitle()),
		Description:  req.GetDescription(),
		Requirements: req.GetRequirements(),
		Salary:       req.GetSalary(),
		Location:     req.GetLocation(),
		Status:       "active",
	}
	if err := s.D.DB.Create(job).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "创建岗位失败: %v", err)
	}
	return &pb.JobResponse{Job: s.toJobPB(job)}, nil
}

func (s *JobService) UpdateJob(ctx context.Context, req *pb.UpdateJobRequest) (*pb.JobResponse, error) {
	var job model.Job
	if err := s.D.DB.First(&job, req.GetJobId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "岗位不存在")
		}
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	if job.HRID != req.GetHrId() {
		return nil, status.Error(codes.PermissionDenied, "无权操作他人岗位")
	}
	if req.GetTitle() != "" {
		job.Title = strings.TrimSpace(req.GetTitle())
	}
	job.Description = req.GetDescription()
	job.Requirements = req.GetRequirements()
	if req.GetSalary() != "" {
		job.Salary = req.GetSalary()
	}
	if req.GetLocation() != "" {
		job.Location = req.GetLocation()
	}
	if req.GetStatus() != "" {
		if req.GetStatus() != "active" && req.GetStatus() != "offline" {
			return nil, status.Error(codes.InvalidArgument, "status 取值非法")
		}
		job.Status = req.GetStatus()
	}
	if err := s.D.DB.Save(&job).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.JobResponse{Job: s.toJobPB(&job)}, nil
}

func (s *JobService) DeleteJob(ctx context.Context, req *pb.JobIDRequest) (*pb.Empty, error) {
	var job model.Job
	if err := s.D.DB.First(&job, req.GetJobId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "岗位不存在")
		}
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	if job.HRID != req.GetHrId() {
		return nil, status.Error(codes.PermissionDenied, "无权操作他人岗位")
	}
	// 软下架：状态置为 offline；硬删除可能导致投递历史悬挂，因此不做硬删除。
	if err := s.D.DB.Model(&job).Update("status", "offline").Error; err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.Empty{}, nil
}

func (s *JobService) GetJob(ctx context.Context, req *pb.JobIDRequest) (*pb.JobResponse, error) {
	var job model.Job
	if err := s.D.DB.First(&job, req.GetJobId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "岗位不存在")
		}
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.JobResponse{Job: s.toJobPB(&job)}, nil
}

func (s *JobService) ListJobs(ctx context.Context, req *pb.ListJobsRequest) (*pb.ListJobsResponse, error) {
	page := int(req.GetPage())
	size := int(req.GetPageSize())
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 10
	}

	q := s.D.DB.Model(&model.Job{})
	if req.GetHrId() > 0 {
		q = q.Where("hr_id = ?", req.GetHrId())
	}
	if req.GetOnlyActive() {
		q = q.Where("status = ?", "active")
	}
	if kw := strings.TrimSpace(req.GetKeyword()); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("title LIKE ? OR description LIKE ? OR requirements LIKE ?", like, like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	var jobs []model.Job
	if err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&jobs).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	resp := &pb.ListJobsResponse{Total: total}
	for i := range jobs {
		resp.Jobs = append(resp.Jobs, s.toJobPB(&jobs[i]))
	}
	return resp, nil
}

func (s *JobService) toJobPB(j *model.Job) *pb.Job {
	var hrName string
	var u model.User
	if err := s.D.DB.Select("username").First(&u, j.HRID).Error; err == nil {
		hrName = u.Username
	}
	var cnt int64
	s.D.DB.Model(&model.Application{}).Where("job_id = ?", j.ID).Count(&cnt)
	return &pb.Job{
		Id:               j.ID,
		HrId:             j.HRID,
		HrUsername:       hrName,
		Title:            j.Title,
		Description:      j.Description,
		Requirements:     j.Requirements,
		Salary:           j.Salary,
		Location:         j.Location,
		Status:           j.Status,
		CreatedAt:        j.CreatedAt.Unix(),
		UpdatedAt:        j.UpdatedAt.Unix(),
		ApplicationCount: cnt,
	}
}

func assertHR(d *dao.DAO, hrID int64) error {
	if hrID == 0 {
		return status.Error(codes.Unauthenticated, "未登录")
	}
	var u model.User
	if err := d.DB.First(&u, hrID).Error; err != nil {
		return status.Error(codes.PermissionDenied, "用户不存在")
	}
	if u.Role != "hr" {
		return status.Error(codes.PermissionDenied, "仅 HR 可操作")
	}
	return nil
}
