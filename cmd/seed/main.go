package main

import (
	"log"

	"app-learning-backend/internal/config"
	"app-learning-backend/internal/models"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg := config.Load()
	db := config.ConnectDatabase(cfg.DatabaseURL)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("gagal hash password: %v", err)
	}

	users := []models.User{
		{
			Name:     "Hasrul Admin",
			Email:    "admin@example.com",
			Password: string(hashedPassword),
		},
		{
			Name:     "Budi Santoso",
			Email:    "budi@example.com",
			Password: string(hashedPassword),
		},
	}

	for i := range users {
		if err := db.Where(models.User{Email: users[i].Email}).FirstOrCreate(&users[i]).Error; err != nil {
			log.Fatalf("gagal seed user %s: %v", users[i].Email, err)
		}
	}

	posts := []models.Post{
		{
			Title:   "Selamat Datang di Mini Blog Go + Vue",
			Content: "Ini adalah artikel contoh pertama. Halaman ini bersifat public sehingga siapa saja bisa membacanya tanpa perlu login.",
			UserID:  users[0].ID,
		},
		{
			Title:   "Mengenal REST API dengan Golang & Gin",
			Content: "Gin adalah web framework Golang yang ringan dan cepat. Dengan Gin, kita bisa memisahkan route public dan route protected menggunakan middleware JWT.",
			UserID:  users[0].ID,
		},
		{
			Title:   "Tips Belajar Vue 3 untuk Pemula",
			Content: "Mulailah dari Composition API (<script setup>), ref/reactive, Vue Router, dan Axios untuk terhubung ke backend API.",
			UserID:  users[1].ID,
		},
		{
			Title:   "Relasi Tabel Sederhana di PostgreSQL dengan GORM",
			Content: "Setiap artikel (Post) memiliki kolom user_id yang berelasi ke tabel users. GORM memudahkan kita memuat data penulis dengan Preload(\"Author\").",
			UserID:  users[1].ID,
		},
	}

	for i := range posts {
		if err := db.Where(models.Post{Title: posts[i].Title, UserID: posts[i].UserID}).FirstOrCreate(&posts[i]).Error; err != nil {
			log.Fatalf("gagal seed post %q: %v", posts[i].Title, err)
		}
	}

	log.Println("Seed selesai!")
	log.Println("Akun demo (password: password123):")
	log.Println("  - admin@example.com")
	log.Println("  - budi@example.com")
}
