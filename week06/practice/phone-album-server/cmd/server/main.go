package main

import (
	"log"
	"os"
	"path/filepath"

	"phone-album-server/internal/config"
	"phone-album-server/internal/database"
	"phone-album-server/internal/router"
)

func main() {
	cfg := config.Load()

	for _, sub := range []string{"avatars", "photos"} {
		if err := os.MkdirAll(filepath.Join(cfg.UploadDir, sub), 0o755); err != nil {
			log.Fatalf("failed to ensure upload dir %s: %v", sub, err)
		}
	}

	database.Init()

	r := router.New()
	addr := ":" + cfg.Port
	log.Printf("phone-album-server listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
