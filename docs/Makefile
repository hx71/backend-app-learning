.PHONY: help setup backend frontend dev run build db-up db-down migrate-up migrate-down seed

help: ## Tampilkan daftar perintah yang tersedia
	@echo "Perintah yang tersedia:"
	@echo "  make setup        - Siapkan .env dan install dependensi frontend"
	@echo "  make run          - Jalankan backend & frontend bersamaan (alias: make dev)"
	@echo "  make backend      - Jalankan backend Golang (port 8080)"
	@echo "  make frontend     - Jalankan frontend Vue.js (port 8001)"
	@echo "  make dev          - Jalankan backend & frontend bersamaan (Ctrl+C untuk stop)"
	@echo "  make build        - Build backend & frontend"
	@echo "  make migrate-up   - Jalankan SQL migration (buat tabel)"
	@echo "  make migrate-down - Rollback SQL migration (hapus tabel)"
	@echo "  make seed         - Isi data contoh (2 user demo + 4 artikel)"
	@echo "  make db-up        - Jalankan PostgreSQL via Docker Compose"
	@echo "  make db-down      - Hentikan PostgreSQL Docker Compose"

setup: ## Siapkan .env backend dan install dependensi frontend
	@cp -n backend/.env.example backend/.env || true
	@cd frontend && npm install

backend: ## Jalankan server backend Golang
	@cd backend && go run ./cmd/server

frontend: ## Jalankan dev server frontend Vue.js
	@cd frontend && npm run dev

run: dev ## Alias untuk make dev (jalankan backend & frontend bersamaan)

dev: ## Jalankan backend dan frontend secara bersamaan
	@trap 'kill 0' INT TERM EXIT; \
	(cd backend && go run ./cmd/server) & \
	(cd frontend && npm run dev) & \
	wait

build: ## Verifikasi build backend dan frontend
	@cd backend && go build ./...
	@cd frontend && npm run build

db-up: ## Jalankan PostgreSQL dengan Docker Compose
	@cd backend && docker compose up -d

db-down: ## Hentikan PostgreSQL Docker Compose
	@cd backend && docker compose down

migrate-up: ## Jalankan SQL migration (buat tabel users & posts)
	@set -a && . ./backend/.env && set +a && PGPASSWORD="$$DB_PASS" psql -h "$$DB_HOST" -p "$$DB_PORT" -U "$$DB_USER" -d "$$DB_NAME" -f backend/migrations/001_create_users_and_posts.up.sql

migrate-down: ## Rollback SQL migration (hapus tabel users & posts)
	@set -a && . ./backend/.env && set +a && PGPASSWORD="$$DB_PASS" psql -h "$$DB_HOST" -p "$$DB_PORT" -U "$$DB_USER" -d "$$DB_NAME" -f backend/migrations/001_create_users_and_posts.down.sql

seed: ## Isi data contoh ke PostgreSQL
	@cd backend && go run ./cmd/seed
