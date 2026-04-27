package router

import (
	"github.com/gin-gonic/gin"

	"phone-album-server/internal/config"
	"phone-album-server/internal/handlers"
	"phone-album-server/internal/middleware"
)

// 路由分组组织：
//
//	/uploads/*              -> 静态资源（直接渲染图片）
//	/api/v1
//	  ├── /register         公开
//	  ├── /login            公开
//	  └── (Auth)
//	      ├── /albums            POST 创建 / GET 我的列表
//	      ├── /albums/public     GET 公开广场（含创建者信息）
//	      └── /albums/:id/photos POST 上传 / GET 列表
func New() *gin.Engine {
	cfg := config.Get()

	r := gin.Default()

	// 静态资源映射：/uploads/* -> ./uploads
	// 前端拿到 avatar_url 或 file_path 后即可直接 GET 渲染
	r.Static("/"+cfg.UploadDir, "./"+cfg.UploadDir)

	// 健康检查
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	{
		// 公开路由组：注册 / 登录
		public := api.Group("")
		{
			public.POST("/register", handlers.Register)
			public.POST("/login", handlers.Login)
		}

		// 鉴权路由组：所有相册/照片接口
		auth := api.Group("")
		auth.Use(middleware.Auth())
		{
			auth.POST("/albums", handlers.CreateAlbum)
			auth.GET("/albums", handlers.ListMyAlbums)
			auth.GET("/albums/public", handlers.ListPublicAlbums)

			auth.POST("/albums/:id/photos", handlers.UploadPhoto)
			auth.GET("/albums/:id/photos", handlers.ListPhotos)
		}
	}

	return r
}
