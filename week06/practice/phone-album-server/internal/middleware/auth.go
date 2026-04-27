package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"phone-album-server/internal/utils"
)

const (
	CtxUserIDKey = "user_id"
)

// JWT 鉴权中间件：
//   - 从 Authorization: Bearer <token> 解析
//   - 校验签名与过期
//   - 把 user_id 写入 c.Set(CtxUserIDKey, uid)
//
// 不通过则返回 401 并 Abort，后续 handler 不再执行
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			utils.Fail(c, http.StatusUnauthorized, "缺少 Authorization Header")
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			utils.Fail(c, http.StatusUnauthorized, "Authorization 格式应为 Bearer <token>")
			c.Abort()
			return
		}

		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			utils.Fail(c, http.StatusUnauthorized, "无效或过期的 Token")
			c.Abort()
			return
		}

		c.Set(CtxUserIDKey, claims.UserID)
		c.Next()
	}
}

// 从上下文取当前用户 ID（已通过 Auth 中间件确保存在）
func CurrentUserID(c *gin.Context) uint {
	v, ok := c.Get(CtxUserIDKey)
	if !ok {
		return 0
	}
	id, _ := v.(uint)
	return id
}
