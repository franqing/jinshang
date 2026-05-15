package resp

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	CodeOK              = 0
	ErrBadRequest       = 40001
	ErrUnauthorized     = 40101
	ErrForbidden        = 40301
	ErrNotFound         = 40401
	ErrConflict         = 40901
	ErrAIUpstream       = 50201
	ErrAIParse          = 50202
	ErrInternal         = 50001
)

type envelope struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, envelope{Code: CodeOK, Message: "ok", Data: data})
}

func Fail(c *gin.Context, httpStatus int, code int, msg string) {
	c.JSON(httpStatus, envelope{Code: code, Message: msg})
}
