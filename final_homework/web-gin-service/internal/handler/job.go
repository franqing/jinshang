package handler

import (
	"context"
	"strconv"
	"time"

	"web-gin-service/internal/rpcclient"

	pb "logic-grpc-service/pkg/pb"

	"github.com/gin-gonic/gin"
)

type JobHandler struct {
	Clients *rpcclient.Clients
	Timeout time.Duration
}

type jobReq struct {
	Title        string `json:"title" binding:"required,min=1,max=128"`
	Description  string `json:"description"`
	Requirements string `json:"requirements"`
	Salary       string `json:"salary"`
	Location     string `json:"location"`
}

func (h *JobHandler) Create(c *gin.Context) {
	uid, _, _, _ := CurrentUser(c)
	var req jobReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Job.CreateJob(ctx, &pb.CreateJobRequest{
		HrId:         uid,
		Title:        req.Title,
		Description:  req.Description,
		Requirements: req.Requirements,
		Salary:       req.Salary,
		Location:     req.Location,
	})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp.Job)
}

type jobUpdateReq struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	Requirements string `json:"requirements"`
	Salary       string `json:"salary"`
	Location     string `json:"location"`
	Status       string `json:"status"`
}

func (h *JobHandler) Update(c *gin.Context) {
	uid, _, _, _ := CurrentUser(c)
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		fail(c, 400, "id 非法")
		return
	}
	var req jobUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Job.UpdateJob(ctx, &pb.UpdateJobRequest{
		JobId:        id,
		HrId:         uid,
		Title:        req.Title,
		Description:  req.Description,
		Requirements: req.Requirements,
		Salary:       req.Salary,
		Location:     req.Location,
		Status:       req.Status,
	})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp.Job)
}

func (h *JobHandler) Delete(c *gin.Context) {
	uid, _, _, _ := CurrentUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, 400, "id 非法")
		return
	}
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	if _, err := h.Clients.Job.DeleteJob(ctx, &pb.JobIDRequest{JobId: id, HrId: uid}); err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, nil)
}

// PublicList 游客与登录用户都可访问，只返回 active 岗位。
func (h *JobHandler) PublicList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	keyword := c.Query("keyword")
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Job.ListJobs(ctx, &pb.ListJobsRequest{
		Page:       int32(page),
		PageSize:   int32(size),
		Keyword:    keyword,
		OnlyActive: true,
	})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp)
}

// MyList HR 自己发布的岗位。
func (h *JobHandler) MyList(c *gin.Context) {
	uid, _, _, _ := CurrentUser(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	keyword := c.Query("keyword")
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Job.ListJobs(ctx, &pb.ListJobsRequest{
		Page:     int32(page),
		PageSize: int32(size),
		Keyword:  keyword,
		HrId:     uid,
	})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp)
}

func (h *JobHandler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, 400, "id 非法")
		return
	}
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Job.GetJob(ctx, &pb.JobIDRequest{JobId: id})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp.Job)
}
