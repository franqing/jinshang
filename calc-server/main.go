package main

import (
	"log"
	"net/http"

	"calc-server/config"
	"calc-server/handler"
	"calc-server/storage"
)

func main() {
	cfg := config.Load()

	if err := storage.EnsureDir(cfg.ResultsDir); err != nil {
		log.Fatalf("创建结果目录失败: %v", err)
	}

	mux := http.NewServeMux()

	mux.Handle("/api/calculate", &handler.CalculateHandler{
		ResultsDir: cfg.ResultsDir,
		ReportURL:  cfg.ReportURL,
	})

	mux.Handle("/api/result/list", &handler.ResultListHandler{
		ResultsDir: cfg.ResultsDir,
	})

	mux.Handle("/api/result/detail", &handler.ResultDetailHandler{
		ResultsDir: cfg.ResultsDir,
	})

	addr := ":" + cfg.Port
	log.Printf("分布式计算网关启动，监听 %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
