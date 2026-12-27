---
marp: true
theme: default
paginate: true
style: |
  section pre { line-height: 1.18; }
  section.intro { font-size: 26px; }
  section.compact { font-size: 24px; padding: 35px 55px; }
  section.dense { font-size: 21px; padding: 30px 50px; }
  section.dense pre { font-size: 16px; line-height: 1.2; }

  section { font-family: "Helvetica Neue", sans-serif; color: #243959; background: #f5f8fc; border-top: 8px solid #00b59e; }
  section h2 { color: #10294b; letter-spacing: -0.035em; font-size: 1.55em; }
  section strong { color: #075e68; }
  section code { background: #dfebf5; color: #164782; }
  section pre { background: #102440; border: none; border-radius: 12px; padding: 12px 20px; }
  section pre code, section pre code span { color: #e2f3ff; background: transparent; }
  section pre code .hljs-string, section pre code .hljs-comment { color: #86e8cb; }
  section pre code .hljs-keyword, section pre code .hljs-attr { color: #ffc583; }
  section li::marker { color: #008979; font-weight: bold; }
  section th { background: #173557; color: white; }
  section th strong { color: white; }
  section::after { color: #49708c; font-size: 18px; }
  section.cover { background: radial-gradient(circle at 90% 50%, #126574 0 12%, #10465c 12% 21%, #11314e 21% 30%, #091e39 30%); color: white; padding: 80px; }
  section.cover h1 { color: white; font-size: 66px; letter-spacing: -3px; line-height: 1.12; }
  section.cover h3 { color: #62e4c7; font-size: 27px; }
  section.cover p { max-width: 720px; font-size: 25px; color: #c4d7ec; }
  section.cover::after { display: none; }
  section.agenda ol { padding: 0; list-style: none; counter-reset: item; font-size: 25px; }
  section.agenda li { counter-increment: item; margin: 6px 0; padding: 8px 20px; background: white; border-radius: 8px; }
  section.agenda li::before { content: "0" counter(item); color: #008477; font-weight: bold; margin-right: 22px; }
  section.intro ul { display: grid; grid-template-columns: 1fr 1fr; gap: 18px; padding: 0; list-style: none; }
  section.intro li { background: white; border-left: 5px solid #00b59e; border-radius: 8px; padding: 18px; margin: 0; font-size: 23px; }
  section.intro strong { display: block; font-size: 1.1em; }
  section.intro p strong { display: inline; }

---

<!-- _class: cover -->

# Deploy Go + Vue.js ke VPS
### Docker Compose · Caddy (Auto HTTPS) · GitHub Actions

Panduan praktis untuk pemula: dari laptop lokal hingga aplikasi online di subdomain sendiri.

---

<!-- _class: agenda -->

## Daftar Isi

1. **Pengantar Deployment**
2. **Arsitektur Deployment** — Gambaran besar alur deploy
3. **Tahap 1:** Siapkan Project (`Dockerfile` Backend & Frontend)
4. **Tahap 2:** Setting `docker-compose.prod.yml` & `Caddyfile`
5. **Tahap 3:** Siapkan VPS, DNS Subdomain, SSH Key & GitHub Secrets
6. **Tahap 4:** Workflow GitHub Actions (Auto-Deploy & Manual Trigger)
7. **Verifikasi & Troubleshooting Cepat**

---

<!-- _class: intro -->

## Apa Itu Deployment?

**Deployment** adalah proses menyiapkan dan menjalankan aplikasi di server agar pengguna bisa mengaksesnya lewat internet.

- **VPS (Virtual Private Server)** adalah server virtual yang bisa kamu sewa untuk menjalankan aplikasi sepanjang waktu.
- **Docker** adalah platform untuk mengemas dan menjalankan aplikasi beserta kebutuhannya dalam lingkungan terisolasi yang disebut *container*.
- **Caddy** adalah server web yang mengaktifkan HTTPS secara otomatis dan meneruskan permintaan ke aplikasi sesuai nama domain.
- **GitHub Actions** adalah layanan GitHub untuk menjalankan tugas otomatis, seperti menguji kode dan memperbarui aplikasi di VPS setelah `git push`.

---

<!-- _class: compact -->

## Pilihan Tools CI/CD

Beberapa tools yang bisa digunakan untuk menjalankan build, test, dan deployment aplikasi:

- **GitHub Actions** — terintegrasi dengan repository GitHub; digunakan pada panduan ini.
- **GitLab CI/CD** — pipeline didefinisikan di file `.gitlab-ci.yml`.
- **Jenkins** — fleksibel dan dapat dijalankan di server sendiri.
- **CircleCI** — layanan CI/CD terkelola yang terhubung ke repository.
- **Azure Pipelines** — cocok untuk proyek yang memakai Azure DevOps.

Pilih tool yang sesuai dengan platform repository dan kebutuhan deployment.

---

## Arsitektur Deployment

```text
  [Laptop Lokal] ── git push ──▶ [GitHub Repository]
                                         │
                                  GitHub Actions
                                 (rsync + SSH)
                                         ▼
  ┌───────────────────────── VPS Ubuntu ─────────────────────────┐
  │  [Caddy :80/:443 — Auto HTTPS]                               │
  │     ├── blog.domainkamu.com ──▶ Frontend Vue (dist/)         │
  │     └── api.domainkamu.com  ──▶ Backend Go (:8080)           │
  │                                       │                      │
  │                                 PostgreSQL 16                │
  └──────────────────────────────────────────────────────────────┘
```

- **1 file `docker-compose.prod.yml`** menjalankan semua service sekaligus
- **Caddy** mengurus SSL/HTTPS (Let's Encrypt) secara otomatis

---

<!-- _class: compact -->

## Tahap 1: Siapkan Project yang Siap Deploy

- Pastikan build lokal sukses (`make build`) dan `.env` masuk `.gitignore`
- Tambahkan **`backend/Dockerfile`** & **`frontend/Dockerfile`** + **`frontend/nginx.conf`** (ringan, tanpa compile di VPS agar anti-OOM):
  - **Backend (`alpine:3.21`)**: jalankan binary `./server` hasil compile di GitHub Runner
  - **Frontend (`nginx:alpine`)**: sajikan `dist/` hasil `npm run build` di GitHub Runner + `try_files $uri $uri/ /index.html` (wajib untuk Vue Router)
- File wajib sebelum deploy: `backend/Dockerfile`, `frontend/Dockerfile`, `frontend/nginx.conf`, `docker-compose.prod.yml`, `.github/workflows/deploy.yml`
- Push seluruh project ke branch `main` di GitHub

---

<!-- _class: dense -->

## Tahap 1: Dockerfile untuk Backend

**`backend/Dockerfile`:** *(binary `server` di-compile di GitHub Runner agar VPS tidak OOM)*
```dockerfile
FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY server .
COPY migrations ./migrations
EXPOSE 8080
CMD ["./server"]
```

---

<!-- _class: dense -->

## Tahap 1: Dockerfile & Nginx untuk Frontend

**`frontend/Dockerfile` & `frontend/nginx.conf`:** *(folder `dist/` di-build di GitHub Runner)*
```dockerfile
FROM nginx:alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY dist /usr/share/nginx/html
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```
```nginx
server {
    listen 80;
    root /usr/share/nginx/html;
    index index.html;
    location / { try_files $uri $uri/ /index.html; }
}
```

---

<!-- _class: dense -->

## Tahap 2: Setting Docker Compose & Caddyfile

**`Caddyfile` (Subdomain + Auto HTTPS di Host VPS):**
```caddyfile
blog.web-appx.my.id {
    encode gzip zstd
    reverse_proxy localhost:8001
}

api.web-appx.my.id {
    encode gzip zstd
    reverse_proxy localhost:8080
}
```

**3 Service di `docker-compose.prod.yml`:**
- `postgres` — Database PostgreSQL 16 + volume persisten
- `backend` — REST API Go (expose port `8080:8080`)
- `frontend` — Vue `dist/` via Nginx (expose port `8001:80`)

---

<!-- _class: dense -->

## Tahap 2: Pasang Caddyfile di VPS

**Upload & Reload `Caddyfile` ke VPS (untuk VPS Dedicated / IP publik sendiri):**
```bash
scp -P 22 Caddyfile ubuntu@<IP_VPS>:/tmp/Caddyfile
# Di VPS: sudo sh -c 'cat /tmp/Caddyfile >> /etc/caddy/Caddyfile' && sudo caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
```
> **Catatan NAT VPS (port SSH custom, misal `20212`):** Port `80`/`443` biasanya dipegang gateway VPS — gunakan **Cloudflare Tunnel (`cloudflared`)** ke `localhost:8080` & `localhost:8001`, atau **Domain Forwarding** di panel VPS.

---

## Isi File: `docker-compose.prod.yml`

```yaml
services:
  postgres:
    image: postgres:16-alpine
    restart: unless-stopped
    environment:
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASS}
      POSTGRES_DB: ${DB_NAME}
    volumes: [postgres_data:/var/lib/postgresql/data]
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${DB_USER} -d ${DB_NAME}"]
      interval: 5s
      timeout: 5s
      retries: 5
  backend:
    build: ./backend
    restart: unless-stopped
    depends_on: { postgres: { condition: service_healthy } }
    ports: ["127.0.0.1:8080:8080"]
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
      FRONTEND_URL: https://blog.web-appx.my.id
  frontend:
    build: { context: ./frontend, args: { VITE_API_URL: https://api.web-appx.my.id/api } }
    restart: unless-stopped
    depends_on: [backend]
    ports: ["127.0.0.1:8001:80"]
volumes:
  postgres_data:
```

---

<!-- _class: compact -->

## Tahap 3A: Persiapan VPS & DNS Subdomain

**1. `[Di VPS]` Login SSH (`ssh ubuntu@<IP_VPS>`), lalu jalankan sekali saja:**
```bash
sudo apt update && sudo apt install -y curl git rsync ufw
sudo ufw allow 22,80,443/tcp && sudo ufw --force enable
curl -fsSL https://get.docker.com | sudo sh
sudo usermod -aG docker $USER
sudo mkdir -p /var/www/miniblog && sudo chown -R $USER:$USER /var/www/miniblog
```
*Logout (`exit`) lalu login lagi agar akses `docker` tanpa `sudo` aktif.*

**2. `[Di Panel Domain]` Tambahkan 2 DNS A Record ke IP VPS:**

| Type | Host | Target |
|---|---|---|
| `A` | `blog` | `<IP_VPS_KAMU>` |
| `A` | `api` | `<IP_VPS_KAMU>` |

---

<!-- _class: dense -->

## Tahap 3B: Buat & Hubungkan SSH Key

Simpan kunci publik (`github_deploy.pub`) di VPS dan kunci privat (`github_deploy`) di GitHub Secrets (`VPS_SSH_KEY`).

1. **Buat key baru di laptop dengan nama file unik:**
   ```bash
   ssh-keygen -t ed25519 -C "github-deploy" -f ~/.ssh/github_deploy
   ```
2. **Kirim public key ke VPS. Sesuaikan port SSH jika berbeda dari 22.**
   ```bash
   ssh-copy-id -i ~/.ssh/github_deploy.pub -p 22 ubuntu@<IP_VPS_KAMU>
   ```

---

<!-- _class: compact -->

## Tahap 3B: Tes Login & Salin Private Key

3. **`[Di Laptop Lokal]` Tes login tanpa password** *(jika langsung masuk, key berhasil terupload)*:
   ```bash
   ssh -i ~/.ssh/github_deploy -p 22 ubuntu@<IP_VPS_KAMU>
   ```
4. **`[Di Laptop Lokal]` Copy Private Key untuk tahap 3C:**
   ```bash
   pbcopy < ~/.ssh/github_deploy
   ```

---

<!-- _class: compact -->

## Tahap 3C: Isi GitHub Environment Secrets `[Di GitHub]`

Buka repo GitHub → **Settings** → **Environments** → **New environment** (beri nama `production`, agar terpisah dari `development`) → **Add environment secret**:

| Nama Secret | Contoh Nilai | Fungsi |
|---|---|---|
| `VPS_HOST` | `103.100.100.10` | IP publik VPS |
| `VPS_USER` | `ubuntu` | User SSH VPS |
| `VPS_PORT` | `22` | Port SSH VPS |
| `VPS_SSH_KEY` | *(paste hasil `pbcopy`)* | Private key untuk login otomatis |
| `DB_USER` | `miniblog_user` | Username PostgreSQL |
| `DB_PASS` | `PasswordKuat123` | Password PostgreSQL |
| `DB_NAME` | `miniblog` | Nama database |
| `JWT_SECRET` | `acak-panjang-32-karakter` | Secret token login JWT |

---

<!-- _class: compact -->

## Tahap 4: Workflow GitHub Actions (`.github/workflows/deploy.yml`)

Gunakan alur **3 tahap berurutan: `1. Test` → `2. Build` → `3. Deploy`** (`environment: production`):

1. **Test (`go vet` & `go test`)** — pastikan kode valid dengan Go `1.25`
2. **Build (`go build`)** — pastikan tidak ada error kompilasi
3. **Deploy ke VPS** *(lewati saat PR)*:
   - Compile binary Linux (`CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/server`) di GitHub Runner
   - Kirim `server`, `Dockerfile`, `docker-compose.prod.yml`, `migrations` via `rsync`
   - SSH ke VPS: tulis `.env` (`chmod 600`) lalu jalankan `docker compose -f docker-compose.prod.yml up -d --build`

---

<!-- _class: dense -->

## Isi File: `.github/workflows/deploy.yml` (Backend)

```yaml
name: CI/CD Backend (Test -> Build -> Deploy)
on:
  push: { branches: ["main"], tags: ["v*"] }
  pull_request: { branches: ["main"] }
  workflow_dispatch:
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: "1.25" }
      - run: go vet ./... && go test -v ./...
  build:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: "1.25" }
      - run: go build -v ./...
  deploy:
    needs: build
    if: github.event_name != 'pull_request'
    runs-on: ubuntu-latest
    environment: production
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: "1.25" }
      - run: CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/server
      - run: | # Setup SSH, rsync (server, Dockerfile, docker-compose.prod.yml, migrations),
               # tulis .env (chmod 600), lalu: docker compose -f docker-compose.prod.yml up -d --build
```

---

<!-- _class: dense -->

## Tahap 4: Auto-Deploy

**Mode Auto-Deploy (default):**
```yaml
on:
  push:
    branches: [main]   # Jalan otomatis saat push / Merge PR ke main
  workflow_dispatch:   # Bisa juga dijalankan manual
```

---

<!-- _class: dense -->

## Tahap 4: Manual Deploy & Release Tag

**Mode Manual Saja (matikan auto-deploy):**
```yaml
on:
  # push:
  #   branches: [main]
  workflow_dispatch:   # Hanya jalan saat klik "Run workflow" di tab Actions
```

**Mode Release Tag (Opsional — deploy saat push tag `v1.0.0`):**
```bash
git tag -a v1.0.0 -m "Release v1.0.0" && git push origin v1.0.0
```
*Di `deploy.yml` ganti `branches: [main]` menjadi `tags: ['v*']`. Di GitHub Environment `production`, pastikan **Deployment branches and tags** tetap **No restriction** (atau izinkan `v*`).*

---

<!-- _class: compact -->

## Perbedaan Deploy Backend vs Frontend

| Aspek | Backend (Golang) | Frontend (Vue + Vite) |
|---|---|---|
| **Hasil Build** | Binary Linux (`./server`) | File statis di folder `dist/` |
| **Runtime Docker** | `alpine:3.21` jalankan `./server` | `nginx:alpine` sajikan `dist/` |
| **Database** | Butuh container `postgres` | Tidak butuh database |
| **Env Variable** | Dibaca saat **runtime** (`.env` di VPS) | Ditanam saat **build time** (`VITE_API_URL`) |
| **GitHub Secrets** | 8 secrets (4 SSH + 4 DB/JWT) | 4 secrets (SSH saja) |
| **Port & Routing** | `8080` (Gin router) | `8001` (Nginx `try_files ... /index.html`) |

---

## Verifikasi & Cek Log di VPS

**Verifikasi setelah deploy hijau di tab Actions:**
- Cek API: `https://api.domainkamu.com/api/health` → `{"status":"ok"}`
- Cek Frontend: `https://blog.domainkamu.com` → Register, Login, CRUD Artikel

**Perintah cek status container, log & restart Caddy di VPS:**
```bash
cd /var/www/miniblog
docker compose -f docker-compose.prod.yml ps            # Status container
docker compose -f docker-compose.prod.yml logs backend  # Log Backend Go
sudo systemctl restart caddy                            # Restart Caddy (trigger ulang SSL)
sudo journalctl -u caddy -n 15 --no-pager               # Cek log SSL / Caddy
```

---

<!-- _class: dense -->

## Database Migration, Update & Rollback

**1. Migration & Cek Database di VPS:**
- Struktur tabel (`users`, `posts`) **otomatis dibuat** (`AutoMigrate`) saat container backend pertama kali menyala.
- Data dummy/seed **tidak dijalankan otomatis** di production — isi data lewat fitur Register/Create Post.
- Cek tabel di PostgreSQL Docker:
  ```bash
  docker compose -f docker-compose.prod.yml exec postgres psql -U miniblog_user -d miniblog -c "\dt"
  ```

**2. Update & Rollback setelah Aplikasi Online:**
- **Update fitur/bugfix:** edit di lokal → `git commit` → `git push origin main` → GitHub Actions otomatis rebuild & restart container.
- **Rollback cepat:** `git revert HEAD && git push origin main` (mengembalikan ke commit sebelumnya secara aman).

---

<!-- _class: dense -->

## Troubleshooting Kendala Nyata saat Deploy

| Kendala / Error | Penyebab | Solusi |
|---|---|---|
| `invalid go version '1.26.0'` / `package slices not in GOROOT` | Format `go.mod` 3 digit / Runner pakai Go 1.20 | Ubah `go.mod` ke `go 1.25` & gunakan `actions/setup-go@v5` |
| `Connection reset by peer` saat `docker compose up --build` | VPS kehabisan RAM (OOM) saat compile | Compile binary Go / `dist/` Vue di **GitHub Runner**, lalu `rsync` ke VPS |
| `ssh-copy-id`: `Could not resolve hostname IP:PORT` | Salah format port pada SSH | Pisahkan port dengan flag `-p <PORT>` (bukan `IP:PORT`) |
| `ERR_SSL_PROTOCOL_ERROR` / `404` di NAT VPS | Port 80/443 dipegang gateway NAT VPS | Aktifkan **Domain Forwarding** di panel NAT VPS atau pakai **Cloudflare Tunnel** |

### Terima Kasih!
