package handler

import (
	"net/http"

	"web-gin-service/internal/middleware"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Resp 统一响应体。
type Resp struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

func ok(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Resp{Code: 0, Msg: "ok", Data: data})
}

func fail(c *gin.Context, code int, msg string) {
	c.JSON(code, Resp{Code: code, Msg: msg})
}

// fromGRPC 把 gRPC status 转为 HTTP 状态码 + 错误消息。
func fromGRPC(c *gin.Context, err error) {
	st, ok := status.FromError(err)
	if !ok {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	httpCode := http.StatusInternalServerError
	switch st.Code() {
	case codes.InvalidArgument:
		httpCode = http.StatusBadRequest
	case codes.Unauthenticated:
		httpCode = http.StatusUnauthorized
	case codes.PermissionDenied:
		httpCode = http.StatusForbidden
	case codes.NotFound:
		httpCode = http.StatusNotFound
	case codes.AlreadyExists, codes.FailedPrecondition:
		httpCode = http.StatusConflict
	}
	fail(c, httpCode, st.Message())
}

// CurrentUser 从中间件存入的上下文里取当前用户。
func CurrentUser(c *gin.Context) (int64, string, string, bool) {
	uidRaw, ok := c.Get(middleware.CtxUserID)
	if !ok {
		return 0, "", "", false
	}
	uname, _ := c.Get(middleware.CtxUsername)
	role, _ := c.Get(middleware.CtxRole)
	return uidRaw.(int64), uname.(string), role.(string), true
}
