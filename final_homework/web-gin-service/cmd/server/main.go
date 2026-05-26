package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"web-gin-service/internal/config"
	"web-gin-service/internal/handler"
	"web-gin-service/internal/jwtutil"
	"web-gin-service/internal/middleware"
	"web-gin-service/internal/rpcclient"

	"github.com/gin-gonic/gin"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "config yaml path")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("[web] load config: %v", err)
	}

	clients, err := rpcclient.Dial(cfg.GRPC.LogicAddr)
	if err != nil {
		log.Fatalf("[web] dial logic: %v", err)
	}
	defer clients.Close()

	jwtMgr := jwtutil.NewManager(cfg.JWT.Secret, cfg.JWT.ExpireHours)
	timeout := time.Duration(cfg.GRPC.TimeoutSeconds) * time.Second

	authH := &handler.AuthHandler{Clients: clients, JWT: jwtMgr, Timeout: timeout}
	jobH := &handler.JobHandler{Clients: clients, Timeout: timeout}
	candH := &handler.CandidateHandler{Clients: clients, Timeout: timeout}
	appH := &handler.ApplicationHandler{Clients: clients, Timeout: timeout}
	chatH := &handler.ChatHandler{Clients: clients, Timeout: timeout}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS(cfg.CORS))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	api := r.Group("/api")
	{
		api.POST("/auth/register", authH.Register)
		api.POST("/auth/login", authH.Login)
		api.GET("/auth/me", middleware.Auth(jwtMgr, false), authH.Me)

		// 公共岗位浏览（游客 + 登录用户）
		api.GET("/jobs", jobH.PublicList)
		api.GET("/jobs/:id", jobH.Get)

		// HR 专属（角色校验）
		hr := api.Group("/hr", middleware.Auth(jwtMgr, false), middleware.RequireRole("hr"))
		{
			hr.GET("/jobs", jobH.MyList)
			hr.POST("/jobs", jobH.Create)
			hr.PUT("/jobs/:id", jobH.Update)
			hr.DELETE("/jobs/:id", jobH.Delete)
			hr.GET("/applications", appH.ListByHR)
			hr.GET("/candidates/:candidate_id/resume", candH.ResumeDownload)
			hr.POST("/chat", chatH.Chat)
			hr.GET("/chat/history", chatH.History)
		}

		// 候选人专属
		cand := api.Group("/candidate", middleware.Auth(jwtMgr, false), middleware.RequireRole("candidate"))
		{
			cand.GET("/profile", candH.GetProfile)
			cand.PUT("/profile", candH.UpdateProfile)
			cand.POST("/resume/upload-url", candH.GetUploadURL)
			cand.POST("/resume/confirm", candH.ConfirmUpload)
			cand.POST("/applications", appH.Apply)
			cand.GET("/applications", appH.MyApplications)
			cand.GET("/resume/download", candH.ResumeDownloadSelf)
		}
	}

	srv := &http.Server{
		Addr:         cfg.Server.HTTPAddr,
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeoutSeconds) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeoutSeconds) * time.Second,
	}
	go func() {
		log.Printf("[web] HTTP listening on %s", cfg.Server.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[web] listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("[web] shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
