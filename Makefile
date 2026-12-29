.PHONY: help setup run build vet test migrate-up migrate-down seed db-up db-down

help: ## Tampilkan daftar perintah backend
	@echo "Perintah yang tersedia (folder backend/):"
	@echo "  make setup        - Salin .env.example ke .env"
	@echo "  make run          - Jalankan server Go (port 8080)"
	@echo "  make build        - Build binary ke bin/server"
	@echo "  make vet          - Jalankan go vet"
	@echo "  make test         - Jalankan go test"
	@echo "  make migrate-up   - Jalankan SQL migration (buat tabel)"
	@echo "  make migrate-down - Rollback SQL migration (hapus tabel)"
	@echo "  make seed         - Isi data contoh (2 user demo + 4 artikel)"
	@echo "  make db-up        - Jalankan MySQL via Docker Compose"
	@echo "  make db-down      - Hentikan MySQL Docker Compose"

setup: ## Salin .env.example ke .env jika belum ada
	@cp -n .env.example .env || true

run: ## Jalankan server backend
	@go run ./cmd/server

build: ## Build binary backend
	@go build -o bin/server ./cmd/server

vet: ## Cek kode dengan go vet
	@go vet ./...

test: ## Jalankan unit test
	@go test ./...

migrate-up: ## Jalankan SQL migration
	@go run ./cmd/migrate up

migrate-down: ## Rollback SQL migration
	@go run ./cmd/migrate down

seed: ## Isi data contoh ke MySQL
	@go run ./cmd/seed

db-up: ## Jalankan MySQL dengan Docker Compose
	@docker compose up -d

db-down: ## Hentikan MySQL Docker Compose
	@docker compose down
