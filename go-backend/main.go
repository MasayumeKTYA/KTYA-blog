package main

import (
	"fmt"
	"log"
	"main/internal/database"
	"main/internal/router"
	"main/pkg/config"
	"main/pkg/storage"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load("./config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := database.Init(&cfg.Database); err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}
	defer database.Close()

	if err := storage.InitRedis(&cfg.Redis); err != nil {
		log.Fatalf("Failed to init redis: %v", err)
	}

	if err := storage.InitMinio(&cfg.Minio); err != nil {
		log.Printf("Warning: Failed to init minio: %v", err)
	}

	gin.SetMode(cfg.Server.Mode)

	engine := gin.New()
	router.Setup(engine)

	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Server starting on %s", addr)

	if err := engine.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
