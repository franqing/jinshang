package api

import (
	"errors"
	"strconv"
	"strings"

	"github.com/fanguanqin/wordbook/internal/middleware"
	"github.com/fanguanqin/wordbook/internal/pkg/resp"
	"github.com/fanguanqin/wordbook/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type WordHandler struct {
	svc *service.WordService
}

type wordQueryReq struct {
	Word        string `json:"word"`
	AiProvider  string `json:"ai_provider"`
}

func (h *WordHandler) Query(c *gin.Context) {
	uid, ok := middleware.UserID(c)
	if !ok {
		resp.Fail(c, 401, resp.ErrUnauthorized, "未登录")
		return
	}
	var req wordQueryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, 400, resp.ErrBadRequest, "请求体格式错误")
		return
	}
	out, err := h.svc.Query(uid, req.Word, req.AiProvider)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "不能为空") || strings.Contains(msg, "不支持") {
			resp.Fail(c, 400, resp.ErrBadRequest, msg)
			return
		}
		if strings.Contains(msg, "未配置有效") {
			resp.Fail(c, 400, resp.ErrBadRequest, msg)
			return
		}
		if strings.Contains(msg, "AI JSON") || strings.Contains(msg, "格式不正确") || strings.Contains(msg, "AI 返回") {
			resp.Fail(c, 502, resp.ErrAIParse, msg)
			return
		}
		resp.Fail(c, 502, resp.ErrAIUpstream, msg)
		return
	}
	resp.OK(c, out)
}

func (h *WordHandler) Save(c *gin.Context) {
	uid, ok := middleware.UserID(c)
	if !ok {
		resp.Fail(c, 401, resp.ErrUnauthorized, "未登录")
		return
	}
	var payload service.WordPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		resp.Fail(c, 400, resp.ErrBadRequest, "请求体格式错误")
		return
	}
	uw, err := h.svc.Save(uid, &payload)
	if err != nil {
		msg := err.Error()
		if msg == "该单词已在单词本中" {
			resp.Fail(c, 409, resp.ErrConflict, msg)
			return
		}
		if strings.Contains(msg, "不正确") || strings.Contains(msg, "仅支持") || strings.Contains(msg, "不能为空") {
			resp.Fail(c, 400, resp.ErrBadRequest, msg)
			return
		}
		resp.Fail(c, 500, resp.ErrInternal, "保存失败")
		return
	}
	resp.OK(c, gin.H{"id": uw.ID})
}

func (h *WordHandler) List(c *gin.Context) {
	uid, ok := middleware.UserID(c)
	if !ok {
		resp.Fail(c, 401, resp.ErrUnauthorized, "未登录")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "5"))
	res, err := h.svc.List(uid, page, pageSize)
	if err != nil {
		resp.Fail(c, 500, resp.ErrInternal, "查询失败")
		return
	}
	resp.OK(c, res)
}

func (h *WordHandler) Delete(c *gin.Context) {
	uid, ok := middleware.UserID(c)
	if !ok {
		resp.Fail(c, 401, resp.ErrUnauthorized, "未登录")
		return
	}
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		resp.Fail(c, 400, resp.ErrBadRequest, "无效的单词 ID")
		return
	}
	if err := h.svc.SoftDelete(uid, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			resp.Fail(c, 404, resp.ErrNotFound, "记录不存在")
			return
		}
		resp.Fail(c, 500, resp.ErrInternal, "删除失败")
		return
	}
	resp.OK(c, gin.H{"deleted": true})
}
