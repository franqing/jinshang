package api

import (
	"github.com/fanguanqin/wordbook/internal/config"
	"github.com/fanguanqin/wordbook/internal/pkg/resp"
	"github.com/fanguanqin/wordbook/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	cfg *config.Config
	svc *service.AuthService
}

type registerReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, 400, resp.ErrBadRequest, "请求体格式错误")
		return
	}
	if err := h.svc.Register(req.Username, req.Password); err != nil {
		msg := err.Error()
		if msg == "用户名已存在" {
			resp.Fail(c, 409, resp.ErrConflict, msg)
			return
		}
		if msg == "用户名或密码格式不正确" {
			resp.Fail(c, 400, resp.ErrBadRequest, msg)
			return
		}
		resp.Fail(c, 500, resp.ErrInternal, "注册失败")
		return
	}
	resp.OK(c, gin.H{"username": req.Username})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, 400, resp.ErrBadRequest, "请求体格式错误")
		return
	}
	token, userID, err := h.svc.Login(req.Username, req.Password)
	if err != nil {
		resp.Fail(c, 401, resp.ErrUnauthorized, err.Error())
		return
	}
	resp.OK(c, gin.H{
		"token":      token,
		"expires_in": h.cfg.JWTExpireHours * 3600,
		"user_id":    userID,
	})
}
