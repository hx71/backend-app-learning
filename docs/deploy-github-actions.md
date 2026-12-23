# Panduan Deploy Go + Vue.js ke VPS (Docker Compose + Caddy + GitHub Actions)

Panduan ringkas & detail untuk pemula — dari menyiapkan project, konfigurasi Docker Compose + Caddy (subdomain & HTTPS otomatis), setting Secrets di GitHub, hingga auto-deploy ke VPS.

> **Contoh yang dipakai** *(ganti sesuai milik kamu)*:
> - IP VPS: `103.100.100.10` | User SSH: `ubuntu`
> - Subdomain Frontend: `blog.domainkamu.com`
> - Subdomain Backend API: `api.domainkamu.com`

## Daftar Isi

1. [Siapkan Project yang Siap Deploy](#1-siapkan-project-yang-siap-deploy-di-komputer-lokal)
2. [Setting Docker Compose & Caddyfile](#2-setting-docker-compose--caddyfile-di-komputer-lokal)
3. [Setting VPS, DNS Subdomain & Env/Secrets di GitHub](#3-setting-vps-dns-subdomain--envsecrets-di-github)
   - [3.1. Siapkan VPS & Install Docker](#31-siapkan-vps--install-docker-di-vps)
   - [3.2. Arahkan Subdomain ke VPS](#32-arahkan-subdomain-ke-vps-di-panel-domain)
   - [3.3. Buat SSH Key untuk GitHub Actions](#33-buat-ssh-key-untuk-github-actions-di-komputer-lokal--vps)
   - [3.4. Setting Env & Secrets di GitHub](#34-setting-env--secrets-di-github-di-github)
4. [Lakukan Deployment (GitHub Actions CI/CD)](#4-lakukan-deployment-github-actions-cicd-di-komputer-lokal)
   - [Troubleshooting Cepat](#troubleshooting-cepat-di-vps)

---

## 1. Siapkan Project yang Siap Deploy `[Di Komputer Lokal]`

Pastikan project bisa di-build dan memiliki `Dockerfile` untuk `backend/` dan `frontend/`.

**1.1. Pastikan build lokal aman & `.env` tidak ikut ter-commit:**
```bash
make build
```
*Pastikan `backend/.env` dan `frontend/.env` sudah ada di `.gitignore`.*

**1.2. Buat `backend/Dockerfile`:**
```dockerfile
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

FROM alpine:3.21
WORKDIR /app
COPY --from=builder /app/server .
COPY --from=builder /app/migrations ./migrations
EXPOSE 8080
CMD ["./server"]
```

**1.3. Buat `frontend/Dockerfile`:**
```dockerfile
FROM node:22-alpine AS builder
WORKDIR /app
ARG VITE_API_URL
ENV VITE_API_URL=$VITE_API_URL
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM alpine:3.21
WORKDIR /srv
COPY --from=builder /app/dist ./dist
```
*Stage kedua hanya menyimpan file statis hasil build (`dist/`) yang nanti disajikan oleh Caddy.*

**1.4. Push project ke repository GitHub:**
```bash
git init
git add .
git commit -m "Siapkan project untuk deploy Docker"
git branch -M main
git remote add origin https://github.com/<username>/<nama-repo>.git
git push -u origin main
```

---

## 2. Setting Docker Compose & Caddyfile `[Di Komputer Lokal]`

Kita jalankan **PostgreSQL + Backend Go + Frontend Vue + Caddy (Auto HTTPS)** dalam 1 file `docker-compose.prod.yml` di root project.

**2.1. Buat `Caddyfile` di root project:**
```caddyfile
# Frontend Vue.js (SPA)
blog.domainkamu.com {
    root * /srv/frontend
    encode gzip
    try_files {path} /index.html
    file_server
}

# Backend Golang (Reverse Proxy ke container backend:8080)
api.domainkamu.com {
    encode gzip
    reverse_proxy backend:8080
}
```

**2.2. Buat `docker-compose.prod.yml` di root project:**
```yaml
services:
  postgres:
    image: postgres:16-alpine
    restart: unless-stopped
    environment:
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASS}
      POSTGRES_DB: ${DB_NAME}
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${DB_USER} -d ${DB_NAME}"]
      interval: 5s
      timeout: 5s
      retries: 5

  backend:
    build: ./backend
    restart: unless-stopped
    depends_on:
      postgres:
        condition: service_healthy
    environment:
      PORT: 8080
      DB_CONNECTION: postgres
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: ${DB_USER}
      DB_PASS: ${DB_PASS}
      DB_NAME: ${DB_NAME}
      DB_SSLMODE: disable
      JWT_SECRET: ${JWT_SECRET}
      FRONTEND_URL: https://blog.domainkamu.com

  frontend-builder:
    build:
      context: ./frontend
      args:
        VITE_API_URL: https://api.domainkamu.com/api
    volumes:
      - frontend_dist:/export
    command: sh -c "rm -rf /export/* && cp -r /srv/dist/* /export/"

  caddy:
    image: caddy:2-alpine
    restart: unless-stopped
    depends_on:
      backend:
        condition: service_started
      frontend-builder:
        condition: service_completed_successfully
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./Caddyfile:/etc/caddy/Caddyfile:ro
      - frontend_dist:/srv/frontend:ro
      - caddy_data:/data
      - caddy_config:/config

volumes:
  postgres_data:
  frontend_dist:
  caddy_data:
  caddy_config:
```

---

## 3. Setting VPS, DNS Subdomain & Env/Secrets di GitHub

> **Catatan urutan:** Sebelum isi Secrets di GitHub, kita perlu **SSH Key** dan **Docker di VPS** terlebih dahulu agar GitHub Actions bisa masuk dan menjalankan `docker compose`.

### 3.1. Siapkan VPS & Install Docker `[Di VPS]`
Login ke VPS (`ssh ubuntu@103.100.100.10`), lalu jalankan:
```bash
# Update & buka firewall (SSH, HTTP, HTTPS) + install rsync
sudo apt update && sudo apt install -y curl git rsync ufw
sudo ufw allow 22,80,443/tcp && sudo ufw --force enable

# Install Docker & Docker Compose
curl -fsSL https://get.docker.com | sudo sh
sudo usermod -aG docker $USER

# Buat folder aplikasi
sudo mkdir -p /var/www/miniblog && sudo chown -R $USER:$USER /var/www/miniblog
```
*Logout (`exit`) lalu login SSH lagi agar izin grup `docker` aktif.*

### 3.2. Arahkan Subdomain ke VPS & Upload Caddyfile `[Di Panel Domain & VPS]`
Tambahkan 2 **A Record** di pengaturan DNS domain kamu:

| Type | Name / Host | Value |
|---|---|---|
| `A` | `blog` | `103.100.100.10` |
| `A` | `api` | `103.100.100.10` |

**Upload & aktifkan `Caddyfile` di VPS (jika Caddy berjalan di host VPS):**
```bash
# 1. [Di Laptop Lokal] Kirim Caddyfile ke VPS (ganti 22 jika port SSH berbeda)
scp -P 22 Caddyfile ubuntu@103.100.100.10:/tmp/Caddyfile

# 2. [Di VPS] Tambahkan ke /etc/caddy/Caddyfile (pakai >> agar domain lain tidak tertimpa)
sudo sh -c 'cat /tmp/Caddyfile >> /etc/caddy/Caddyfile'
sudo caddy validate --config /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

### 3.3. Buat SSH Key untuk GitHub Actions `[Di Komputer Lokal & VPS]`
1. `[Di Komputer Lokal]` Buat key (tekan Enter saat ditanya passphrase):
   ```bash
   ssh-keygen -t ed25519 -C "github-deploy" -f ~/.ssh/github_deploy
   cat ~/.ssh/github_deploy.pub   # Copy hasil ini
   ```
2. `[Di VPS]` Tempel public key ke `~/.ssh/authorized_keys`:
   ```bash
   mkdir -p ~/.ssh && chmod 700 ~/.ssh
   nano ~/.ssh/authorized_keys    # Tempel di baris baru, lalu simpan
   chmod 600 ~/.ssh/authorized_keys
   ```
3. `[Di Komputer Lokal]` Ambil private key untuk GitHub Secrets:
   ```bash
   cat ~/.ssh/github_deploy       # Copy seluruh teks termasuk BEGIN & END
   ```

### 3.4. Setting Env & Secrets di GitHub `[Di GitHub]`
Gunakan **GitHub Environments** agar konfigurasi `production` dan `development` terpisah rapi:
1. Buka repository GitHub → **Settings** → **Environments** → klik **New environment**.
2. Beri nama **`production`** (nanti bisa buat `development` juga dengan cara yang sama).
3. Di dalam Environment `production`, bagian **Environment secrets** → klik **Add environment secret**, lalu tambahkan:

| Nama Secret | Contoh Nilai | Keterangan |
|---|---|---|
| `VPS_HOST` | `103.100.100.10` | IP VPS |
| `VPS_USER` | `ubuntu` | User SSH VPS |
| `VPS_PORT` | `22` | Port SSH |
| `VPS_SSH_KEY` | `-----BEGIN OPENSSH...` | Isi private key `github_deploy` |
| `DB_USER` | `miniblog_user` | Username PostgreSQL production |
| `DB_PASS` | `PasswordKuat123` | Password PostgreSQL production |
| `DB_NAME` | `miniblog` | Nama database production |
| `JWT_SECRET` | `string-acak-panjang-32-karakter` | Secret key JWT production |

---

## 4. Lakukan Deployment (GitHub Actions CI/CD) `[Di Komputer Lokal]`

**4.1. Buat file `.github/workflows/deploy.yml`:**
```yaml
name: Deploy with Docker Compose

on:
  push:
    branches: [main]
  workflow_dispatch:

concurrency:
  group: production-deploy
  cancel-in-progress: false

jobs:
  deploy:
    runs-on: ubuntu-latest
    environment: production # Wajib sama dengan nama Environment di GitHub Settings
    steps:
      - name: 1. Checkout kode
        uses: actions/checkout@v4

      - name: 2. Setup SSH Key
        run: |
          mkdir -p ~/.ssh
          echo "${{ secrets.VPS_SSH_KEY }}" > ~/.ssh/id_ed25519
          chmod 600 ~/.ssh/id_ed25519
          ssh-keyscan -p ${{ secrets.VPS_PORT }} -H ${{ secrets.VPS_HOST }} >> ~/.ssh/known_hosts

      - name: 3. Kirim file project ke VPS
        run: |
          rsync -avz --delete \
            --exclude '.git' \
            --exclude '.env' \
            --exclude 'frontend/node_modules' \
            --exclude 'frontend/dist' \
            --exclude 'backend/.env' \
            --exclude 'frontend/.env' \
            -e "ssh -p ${{ secrets.VPS_PORT }}" \
            ./ ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/var/www/miniblog/

      - name: 4. Tulis .env & jalankan Docker Compose di VPS
        run: |
          ssh -p ${{ secrets.VPS_PORT }} ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} << 'EOF'
          cd /var/www/miniblog
          cat > .env << ENVFILE
          DB_USER=${{ secrets.DB_USER }}
          DB_PASS=${{ secrets.DB_PASS }}
          DB_NAME=${{ secrets.DB_NAME }}
          JWT_SECRET=${{ secrets.JWT_SECRET }}
          ENVFILE
          chmod 600 .env

          docker compose -f docker-compose.prod.yml up -d --build
          docker image prune -f
          EOF
```

**4.2. Cara Kerja Auto-Deploy (Kapan Workflow Berjalan Otomatis?)**

Perhatikan bagian `on:` di atas:
- `push: branches: [main]` → **Auto-deploy berjalan otomatis** setiap kali ada perubahan masuk ke branch `main`, baik dari:
  1. **Commit & push langsung ke `main`:**
     ```bash
     git add .
     git commit -m "Update tampilan halaman home"
     git push origin main
     ```
  2. **Merge Pull Request (PR) ke `main`:**
     ```bash
     # Kerja di branch fitur dulu
     git checkout -b fitur-baru
     git add .
     git commit -m "Tambah fitur baru"
     git push origin fitur-baru
     ```
     Lalu buka GitHub → buat **Pull Request** dari `fitur-baru` ke `main` → klik **Merge pull request**. Begitu di-merge, GitHub Actions otomatis langsung melakukan deploy ke VPS.
- `workflow_dispatch:` → Kamu juga bisa menjalankan deploy **secara manual** kapan saja lewat tab **Actions** → pilih workflow → klik **Run workflow**.

> **Ingin mematikan auto-deploy (hanya deploy manual)?**
> Hapus atau beri tanda `#` pada bagian `push:` di `deploy.yml`, sisakan `workflow_dispatch:` saja:
> ```yaml
> on:
>   # push:
>   #   branches: [main]
>   workflow_dispatch: # Hanya jalan saat diklik manual di tab Actions
> ```
> Dengan begitu, `git push` atau merge ke `main` tidak akan langsung deploy — kamu yang menentukan kapan deploy lewat tombol **Run workflow** di GitHub.

**4.3. Commit & push pertama ke branch `main` untuk mulai deploy:**
```bash
git add .
git commit -m "Tambahkan Dockerfile, Caddyfile, Docker Compose, dan GitHub Actions"
git push origin main
```

**4.4. Verifikasi Hasil Deploy:**
1. Buka tab **Actions** di GitHub → pastikan workflow berwarna hijau (✓).
2. Buka `https://api.domainkamu.com/api/health` → harus muncul `{"status":"ok"}`.
3. Buka `https://blog.domainkamu.com` → aplikasi Mini Blog sudah live dengan HTTPS otomatis!

### Troubleshooting Cepat `[Di VPS]`
```bash
cd /var/www/miniblog
docker compose -f docker-compose.prod.yml ps            # Cek status semua container
docker compose -f docker-compose.prod.yml logs backend  # Cek log error backend Go
docker compose -f docker-compose.prod.yml logs caddy    # Cek log SSL / Caddy
```
