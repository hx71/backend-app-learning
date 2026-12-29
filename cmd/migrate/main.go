package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	"app-learning-backend/internal/config"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	direction := "up"
	if len(os.Args) > 1 {
		direction = strings.ToLower(os.Args[1])
	}

	var filePath string
	switch direction {
	case "up":
		filePath = "migrations/001_create_users_and_posts.up.sql"
	case "down":
		filePath = "migrations/001_create_users_and_posts.down.sql"
	default:
		log.Fatalf("argumen tidak valid: %s (gunakan 'up' atau 'down')", direction)
	}

	sqlBytes, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatalf("gagal membaca file migration %s: %v", filePath, err)
	}

	cfg := config.Load()
	dsn := cfg.DatabaseURL + "&multiStatements=true"

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("gagal membuka koneksi MySQL: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("gagal terhubung ke MySQL (%s:%s/%s): %v", cfg.DBHost, cfg.DBPort, cfg.DBName, err)
	}

	if _, err := db.Exec(string(sqlBytes)); err != nil {
		log.Fatalf("gagal menjalankan migration %s: %v", direction, err)
	}

	fmt.Printf("Migration %s berhasil dijalankan (%s)\n", direction, filePath)
}
