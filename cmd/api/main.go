package main

import (
	"file-storage/internal/config"
	"log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	app, err := NewApp(cfg)
	if err != nil {
		log.Fatalf("app init error: %v", err)
	}

	log.Printf("Server running on :%s", cfg.App.Port)
	if err := app.Run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}