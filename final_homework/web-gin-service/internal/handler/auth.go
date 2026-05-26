package handler

import (
	"context"
	"time"

	"web-gin-service/internal/jwtutil"
	"web-gin-service/internal/rpcclient"

	pb "logic-grpc-service/pkg/pb"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	Clients *rpcclient.Clients
	JWT     *jwtutil.Manager
	Timeout time.Duration
}

type registerReq struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Password string `json:"password" binding:"required,min=6,max=64"`
	Role     string `json:"role" binding:"required,oneof=hr candidate"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Auth.Register(ctx, &pb.RegisterRequest{
		Username: req.Username,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	token, err := h.JWT.Issue(resp.User.Id, resp.User.Username, resp.User.Role)
	if err != nil {
		fail(c, 500, err.Error())
		return
	}
	ok(c, gin.H{"token": token, "user": resp.User})
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Auth.Login(ctx, &pb.LoginRequest{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	token, err := h.JWT.Issue(resp.User.Id, resp.User.Username, resp.User.Role)
	if err != nil {
		fail(c, 500, err.Error())
		return
	}
	ok(c, gin.H{"token": token, "user": resp.User})
}

func (h *AuthHandler) Me(c *gin.Context) {
	uid, uname, role, exists := CurrentUser(c)
	if !exists {
		fail(c, 401, "未登录")
		return
	}
	ok(c, gin.H{"id": uid, "username": uname, "role": role})
}
