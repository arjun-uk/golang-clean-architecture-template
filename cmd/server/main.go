package main

import (
	"log"
	"myapp/config"
	"myapp/internal/app/http"
	"myapp/internal/app/models"
	"myapp/internal/pkg/db"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Config load error: %v", err)
	}

	db.ConnectDatabase(cfg)

	// Auto-migrate models
	db.DB.AutoMigrate(&models.User{})

	r := gin.Default()
	http.RegisterRoutes(r)

	log.Printf("%s running on port %s", cfg.AppName, cfg.Port)
	r.Run(":" + cfg.Port)
}
