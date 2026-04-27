package utils

import "github.com/gin-gonic/gin"

// 统一响应结构
//
//	{
//	  "code": 0,
//	  "message": "ok",
//	  "data": { ... }
//	}
//
// 错误时 code 与 HTTP status 对齐（如 400/401/403/404/500）。
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(200, Response{Code: 0, Message: "ok", Data: data})
}

func Fail(c *gin.Context, status int, message string) {
	c.JSON(status, Response{Code: status, Message: message})
}
