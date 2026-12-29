# Mini Blog Backend (Go + Gin + PostgreSQL + GORM)

Backend REST API sederhana untuk pembelajaran **Golang + Vue.js** (project terpisah).  
Fitur utama: **Halaman Public (baca artikel tanpa login)** + **Auth JWT (Register/Login)** + **CRUD Artikel** milik sendiri.

## Prasyarat
- Go 1.23+
- PostgreSQL (lokal atau via Docker)

## Cara Menjalankan

1. **Siapkan PostgreSQL** (bisa langsung pakai Docker Compose yang tersedia):
   ```bash
   docker compose up -d
   ```
   *(Atau buat database `miniblog` di PostgreSQL lokal kamu.)*

2. **Salin file environment:**
   ```bash
   cp .env.example .env
   ```
   Sesuaikan `DATABASE_URL` jika username/password/port PostgreSQL kamu berbeda.

3. **Jalankan server:**
   ```bash
   go run ./cmd/server
   ```
   GORM akan otomatis membuat tabel `users` dan `posts` saat server pertama kali dijalankan.

## Daftar Endpoint

| Method | Endpoint | Akses | Keterangan |
|---|---|---|---|
| `GET` | `/api/health` | Public | Cek status server |
| `GET` | `/api/version` | Public | Ambil versi API |
| `POST` | `/api/auth/register` | Public | Daftar akun baru (mengembalikan JWT) |
| `POST` | `/api/auth/login` | Public | Login akun (mengembalikan JWT) |
| `GET` | `/api/posts` | Public | Ambil semua artikel (mendukung `?q=kata`) |
| `GET` | `/api/posts/:id` | Public | Ambil detail artikel |
| `GET` | `/api/me` | Protected | Ambil profil user yang sedang login |
| `POST` | `/api/posts` | Protected | Buat artikel baru |
| `PUT` | `/api/posts/:id` | Protected | Edit artikel milik sendiri |
| `DELETE` | `/api/posts/:id` | Protected | Hapus artikel milik sendiri |

## Contoh Uji Coba dengan `curl`

**1. Register:**
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Hasrul","email":"hasrul@example.com","password":"password123"}'
```

**2. Buat Artikel (ganti `<TOKEN>` dengan token dari response register/login):**
```bash
curl -X POST http://localhost:8080/api/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"title":"Belajar Golang & Vue","content":"Ini artikel pertama saya!"}'
```

**3. Lihat Artikel Public (tanpa token):**
```bash
curl http://localhost:8080/api/posts
```
# backend-app-learning
