package main

import (
	"log"
	_ "time/tzdata" // 嵌入时区数据，Alpine 等精简环境也能 LoadLocation

	"github.com/fanguanqin/wordbook/internal/api"
	"github.com/fanguanqin/wordbook/internal/config"
	"github.com/fanguanqin/wordbook/internal/database"
	"github.com/fanguanqin/wordbook/internal/service"
	"github.com/fanguanqin/wordbook/internal/service/ai"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("配置加载失败: %v", err)
	}

	db, err := database.New(cfg)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	authSvc := service.NewAuthService(db, cfg)
	aiClient := ai.NewClient(cfg)
	wordSvc := service.NewWordService(db, aiClient)

	r := api.NewRouter(cfg, authSvc, wordSvc)

	addr := ":" + cfg.Port
	log.Printf("监听 %s （严禁在后端启用 CORS，请通过 Vite / Nginx 代理访问）", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
