package handler

import (
	"context"
	"path"
	"strconv"
	"strings"
	"time"

	"web-gin-service/internal/rpcclient"

	pb "logic-grpc-service/pkg/pb"

	"github.com/gin-gonic/gin"
)

type CandidateHandler struct {
	Clients *rpcclient.Clients
	Timeout time.Duration
}

type profileReq struct {
	Name       string `json:"name" binding:"required,min=1,max=32"`
	Phone      string `json:"phone" binding:"required,min=5,max=32"`
	Education  string `json:"education"`
	School     string `json:"school"`
	Experience string `json:"experience"`
	Skills     string `json:"skills"`
}

func (h *CandidateHandler) UpdateProfile(c *gin.Context) {
	uid, _, _, _ := CurrentUser(c)
	var req profileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Candidate.UpdateProfile(ctx, &pb.UpdateProfileRequest{
		UserId:     uid,
		Name:       req.Name,
		Phone:      req.Phone,
		Education:  req.Education,
		School:     req.School,
		Experience: req.Experience,
		Skills:     req.Skills,
	})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp.Profile)
}

func (h *CandidateHandler) GetProfile(c *gin.Context) {
	uid, _, _, _ := CurrentUser(c)
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Candidate.GetProfile(ctx, &pb.ProfileRequest{UserId: uid})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp.Profile)
}

type uploadURLReq struct {
	Filename    string `json:"filename" binding:"required"`
	ContentType string `json:"content_type"`
}

var allowedExt = map[string]bool{".pdf": true, ".doc": true, ".docx": true}

func (h *CandidateHandler) GetUploadURL(c *gin.Context) {
	uid, _, _, _ := CurrentUser(c)
	var req uploadURLReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	ext := strings.ToLower(path.Ext(req.Filename))
	if !allowedExt[ext] {
		fail(c, 400, "仅支持 PDF/DOC/DOCX 三种格式")
		return
	}
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Candidate.GetResumeUploadURL(ctx, &pb.ResumeUploadURLRequest{
		UserId:      uid,
		Filename:    req.Filename,
		ContentType: req.ContentType,
	})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp)
}

type confirmReq struct {
	ObjectKey string `json:"object_key" binding:"required"`
	Filename  string `json:"filename" binding:"required"`
}

func (h *CandidateHandler) ConfirmUpload(c *gin.Context) {
	uid, _, _, _ := CurrentUser(c)
	var req confirmReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Candidate.ConfirmResume(ctx, &pb.ResumeConfirmRequest{
		UserId:    uid,
		ObjectKey: req.ObjectKey,
		Filename:  req.Filename,
	})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp.Profile)
}

// ResumeDownload HR 用 candidate_id 查询其他候选人简历的签名链接。
func (h *CandidateHandler) ResumeDownload(c *gin.Context) {
	uid, _, role, _ := CurrentUser(c)
	candidateID, err := strconv.ParseInt(c.Param("candidate_id"), 10, 64)
	if err != nil {
		fail(c, 400, "candidate_id 非法")
		return
	}
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Candidate.GetResumeDownloadURL(ctx, &pb.ResumeDownloadURLRequest{
		UserId:      uid,
		CandidateId: candidateID,
		ViewerRole:  role,
	})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp)
}

// ResumeDownloadSelf 候选人下载本人简历预览链接。
func (h *CandidateHandler) ResumeDownloadSelf(c *gin.Context) {
	uid, _, role, _ := CurrentUser(c)
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Candidate.GetResumeDownloadURL(ctx, &pb.ResumeDownloadURLRequest{
		UserId:      uid,
		CandidateId: uid,
		ViewerRole:  role,
	})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp)
}
