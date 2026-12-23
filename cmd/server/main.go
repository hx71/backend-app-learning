package main

import (
	"log"

	"app-learning-backend/internal/config"
	"app-learning-backend/internal/routes"
)

func main() {
	cfg := config.Load()
	db := config.ConnectDatabase(cfg.DatabaseURL)

	router := routes.SetupRouter(db, cfg)

	addr := ":" + cfg.Port
	log.Printf("Server berjalan di http://localhost%s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("gagal menjalankan server: %v", err)
	}
}
