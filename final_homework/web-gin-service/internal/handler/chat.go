package handler

import (
	"context"
	"strconv"
	"time"

	"web-gin-service/internal/rpcclient"

	pb "logic-grpc-service/pkg/pb"

	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	Clients *rpcclient.Clients
	Timeout time.Duration
}

type chatReq struct {
	Question string `json:"question" binding:"required,min=1,max=500"`
}

func (h *ChatHandler) Chat(c *gin.Context) {
	uid, _, _, _ := CurrentUser(c)
	var req chatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	// AI 调用可能耗时较久，单独放宽超时。
	ctx, cancel := context.WithTimeout(c, h.Timeout*4)
	defer cancel()
	resp, err := h.Clients.Chat.Chat(ctx, &pb.ChatRequest{HrId: uid, Question: req.Question})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp)
}

func (h *ChatHandler) History(c *gin.Context) {
	uid, _, _, _ := CurrentUser(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	ctx, cancel := context.WithTimeout(c, h.Timeout)
	defer cancel()
	resp, err := h.Clients.Chat.History(ctx, &pb.ChatHistoryRequest{HrId: uid, Limit: int32(limit)})
	if err != nil {
		fromGRPC(c, err)
		return
	}
	ok(c, resp)
}
