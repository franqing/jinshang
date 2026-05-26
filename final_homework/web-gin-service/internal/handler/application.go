package handler

import (
	"context"
	"strconv"
	"time"

	"web-gin-service/internal/rpcclient"

	pb "logic-grpc-service/pkg/pb"

	"github.com/gin-gonic/gin"
)

type ApplicationHandler struct {
	Clients *rpcclient.Clients
	Timeout time.Duration
}

type applyReq struct {
	JobID int64 `json:"job_id" binding:"required"`
}

func (h *ApplicationHandler) Apply(c *gin.Context) {
	uid, _, _, _ := CurrentUser(c)
	var req applyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	if _, err := h.Clients.Application.Apply(ctx, &pb.ApplyRequest{
		CandidateId: uid,
		JobId:       req.JobID,
	}); err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, gin.H{"job_id": req.JobID})
}

func (h *ApplicationHandler) ListByHR(c *gin.Context) {
	uid, _, _, _ := CurrentUser(c)
	jobID, _ := strconv.ParseInt(c.Query("job_id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Application.ListApplications(ctx, &pb.ListApplicationsRequest{
		HrId:     uid,
		JobId:    jobID,
		Page:     int32(page),
		PageSize: int32(size),
	})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp)
}

func (h *ApplicationHandler) MyApplications(c *gin.Context) {
	uid, _, _, _ := CurrentUser(c)
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Application.MyApplications(ctx, &pb.MyApplicationsRequest{CandidateId: uid})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp)
}
