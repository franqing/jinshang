package middleware

import (
	"strings"

	"github.com/fanguanqin/wordbook/internal/config"
	"github.com/fanguanqin/wordbook/internal/pkg/jwtutil"
	"github.com/fanguanqin/wordbook/internal/pkg/resp"
	"github.com/gin-gonic/gin"
)

const ctxUserIDKey = "user_id"

func JWTAuth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if h == "" || !strings.HasPrefix(strings.ToLower(h), "bearer ") {
			resp.Fail(c, 401, resp.ErrUnauthorized, "缺少或无效的 Authorization 头")
			c.Abort()
			return
		}
		raw := strings.TrimSpace(h[7:])
		claims, err := jwtutil.Parse(raw, cfg.JWTSecret)
		if err != nil {
			resp.Fail(c, 401, resp.ErrUnauthorized, "Token 无效或已过期")
			c.Abort()
			return
		}
		c.Set(ctxUserIDKey, claims.UserID)
		c.Next()
	}
}

func UserID(c *gin.Context) (uint64, bool) {
	v, ok := c.Get(ctxUserIDKey)
	if !ok {
		return 0, false
	}
	id, ok := v.(uint64)
	return id, ok
}
