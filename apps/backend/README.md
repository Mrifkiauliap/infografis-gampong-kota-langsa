# Backend API — Infografis Gampong Kota Langsa

REST JSON & GeoJSON API berbasis Golang (`chi`, `sqlc`, MySQL/MariaDB, JWT Access + Refresh Token, dan RBAC dinamis sederhana).

## Struktur Modul (`Modular Monolith`)

```text
apps/backend/
├── cmd/api/main.go                 # Entrypoint server
├── internal/
│   ├── config/                     # Konfigurasi environment (APP_ENV: local|test|production, APP_DEBUG, LOG_*)
│   ├── database/
│   │   ├── mysql.go                # Koneksi MySQL/MariaDB
│   │   └── sqlc/                   # Kode Go hasil generate sqlc
│   ├── logger/                     # Konfigurasi log/slog (text di local/test, json di production)
│   ├── middleware/                 # CORS, RequestLogger, Recoverer (panic stack), JWT Access Auth, RequirePermission
│   ├── response/                   # Wrapper JSON standar, ErrorWithAudit, & InternalError
│   ├── server/                     # Central chi router
│   └── modules/
│       ├── health/                 # Health check & status koneksi DB
│       ├── auth/                   # Login, refresh rotation, GET/PUT /auth/me, ganti password, logout (pencabutan JTI + sesi)
│       ├── rbac/                   # Manajemen role & permission dinamis
│       ├── users/                  # Manajemen akun pengguna
│       ├── gampong/                # Bootstrap, profil gampong, boundaries, statistik, SDGs, indikator
│       ├── layers/                 # Lapisan peta, map_features, & import GeoJSON
│       ├── media/                  # Upload & akses file media terautentikasi
│       └── importer/               # (Scaffold) Import CSV/XLSX
├── queries/                        # Query SQL untuk sqlc
├── migrations/                     # Skema & seed awal MySQL/MariaDB
└── storage/uploads/                # Penyimpanan privat media upload
```

## Menjalankan Secara Lokal

1. Salin environment:
   ```bash
   cp .env.example .env
   ```
2. Pastikan MySQL/MariaDB berjalan. Saat startup (`AUTO_MIGRATE=true`), server otomatis membuat database jika belum ada, menjalankan migrasi `migrations/*.up.sql` (`0001..0008`), dan membuat akun admin awal dari `BOOTSTRAP_ADMIN_*`. Jika `SEED_ROLE_ACCOUNTS=true`, sistem juga menambahkan akun peran awal (`staf.pemko@langsakota.go.id`, `petugas@langsakota.go.id`, `gampong@langsakota.go.id`, `peninjau@langsakota.go.id`) memakai `BOOTSTRAP_STAFF_PASSWORD` secara idempoten.
3. Jika mengubah query di `queries/*.sql`, generate ulang kode `sqlc`:
   ```bash
   sqlc generate
   ```
4. Jalankan server:
   ```bash
   go run ./cmd/api
   ```
   Atau dengan hot-reload memakai [`.air.toml`](.air.toml) jika `air` terpasang (`go install github.com/air-verse/air@latest`):
   ```bash
   air
   ```
5. (Dev only) Untuk reset & migrasi ulang database dari awal:
   ```bash
   go run ./cmd/api -reset-db
   ```

## Menjalankan Unit Test

```bash
go test ./...
```
