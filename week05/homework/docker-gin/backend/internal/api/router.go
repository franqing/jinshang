package api

import (
	"github.com/fanguanqin/wordbook/internal/config"
	"github.com/fanguanqin/wordbook/internal/middleware"
	"github.com/fanguanqin/wordbook/internal/service"
	"github.com/gin-gonic/gin"
)

func NewRouter(cfg *config.Config, authSvc *service.AuthService, wordSvc *service.WordService) *gin.Engine {
	r := gin.Default()

	authH := &AuthHandler{cfg: cfg, svc: authSvc}
	wordH := &WordHandler{svc: wordSvc}

	api := r.Group("/api")
	{
		api.POST("/auth/register", authH.Register)
		api.POST("/auth/login", authH.Login)

		protected := api.Group("")
		protected.Use(middleware.JWTAuth(cfg))
		{
			protected.POST("/words/query", wordH.Query)
			protected.POST("/words/save", wordH.Save)
			protected.GET("/words", wordH.List)
			protected.DELETE("/words/:id", wordH.Delete)
		}
	}

	return r
}
