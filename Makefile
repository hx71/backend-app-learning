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
	@echo "  make db-up        - Jalankan PostgreSQL via Docker Compose"
	@echo "  make db-down      - Hentikan PostgreSQL Docker Compose"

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
	@set -a && . ./.env && set +a && PGPASSWORD="$$DB_PASS" psql -h "$$DB_HOST" -p "$$DB_PORT" -U "$$DB_USER" -d "$$DB_NAME" -f migrations/001_create_users_and_posts.up.sql

migrate-down: ## Rollback SQL migration
	@set -a && . ./.env && set +a && PGPASSWORD="$$DB_PASS" psql -h "$$DB_HOST" -p "$$DB_PORT" -U "$$DB_USER" -d "$$DB_NAME" -f migrations/001_create_users_and_posts.down.sql

seed: ## Isi data contoh ke PostgreSQL
	@go run ./cmd/seed

db-up: ## Jalankan PostgreSQL dengan Docker Compose
	@docker compose up -d

db-down: ## Hentikan PostgreSQL Docker Compose
	@docker compose down
