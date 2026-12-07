# Infografis Gampong Kota Langsa

Aplikasi sistem informasi geospasial dan infografis interaktif untuk gampong-gampong di Kota Langsa, Aceh (**akses berbasis login / auth-only dengan RBAC sederhana yang dapat dikelola admin**). Menampilkan peta interaktif dengan lapisan tematik (risiko bencana, ekosistem mangrove, kualitas air, infrastruktur, dan inovasi), profil desa, galeri, skor SDGs Desa, statistik utama, serta indikator kunci sesuai hak akses peran dan izin masing-masing pengguna.

## Struktur Repositori

```text
infografis-gampong-kota-langsa/
├── apps/
│   ├── frontend/            # Vue 3 + TypeScript + Vite + Pinia + Vue Router
│   └── backend/             # REST API Golang (Modular Monolith + sqlc)
├── data/                    # Dataset mentah (GeoJSON batas gampong, CSV/Excel BPS/gampong)
├── docker/                  # Konfigurasi Docker & Compose untuk dev dan deploy VPS
├── docs/
│   ├── backend/
│   │   ├── architecture.md  # Arsitektur backend (Go-first, Auth-Only + RBAC, jalur porting PHP)
│   │   ├── database.md      # ERD dan skema tabel MySQL/MariaDB
│   │   └── contract.md      # Kontrak REST API, matriks RBAC, & payload untuk frontend Vue
│   ├── frontend/
│   │   └── styling.md       # Panduan UI/styling frontend
│   └── referensi.jpeg       # Referensi tampilan antarmuka & fitur utama
├── AGENTS.md                # Panduan kerja lintas-agent & developer (analisis, aturan teknis, sinkronisasi docs)
├── CLAUDE.md                # Pointer untuk Claude Code menuju AGENTS.md
└── README.md
```

## Ringkasan Tech Stack

- **Frontend:** Vue 3 (`<script setup>`), TypeScript, Vite, Pinia, Vue Router, Tailwind CSS, Leaflet 2D/3D Perspektif, dan Lucide Icons (`apps/frontend/`).
- **Backend (Target Utama):** Golang (Modular Monolith REST API) dengan `chi`, `sqlc`, JWT Auth, dan RBAC middleware.
- **Database:** MySQL 8.0 / MariaDB 10.6+ (dipilih agar mudah dijalankan di Docker/VPS sekaligus kompatibel jika harus bermigrasi ke shared hosting cPanel).
- **Alternatif Darurat Backend:** Desain API dan database dibuat *stateless* dan *MySQL-compatible* sehingga dapat ditulis ulang ke Laravel / CodeIgniter 4 tanpa mengubah frontend.

## Dokumentasi

- [Panduan Kerja Agent & Developer (AGENTS.md)](AGENTS.md)
- [Arsitektur Backend](docs/backend/architecture.md)
- [Skema Database & ERD](docs/backend/database.md)
- [Kontrak REST API & RBAC](docs/backend/contract.md)
- [Referensi UI](docs/referensi.jpeg)

## Menjalankan Frontend (Saat Ini)

Prasyarat Node.js: `^22.18.0 || >=24.12.0` (sesuai `apps/frontend/package.json`).

```bash
cd apps/frontend
npm install
npm run dev
```

Perintah validasi frontend yang tersedia:

```bash
npm run type-check
npm run lint
npm run test:unit
npm run build
```

## Menjalankan Backend (Golang)

Lihat panduan lengkap di [apps/backend/README.md](apps/backend/README.md). Secara ringkas:

```bash
cd apps/backend
cp .env.example .env   # sesuaikan DB_DSN & JWT_SECRET
go run ./cmd/api       # otomatis membuat DB (jika diizinkan), migrasi, seed, & bootstrap admin
```

- Reset & migrasi ulang database (non-production): `go run ./cmd/api --reset-db`
- Unit test backend: `go test ./...`
- Menjalankan seluruh stack via Docker (`db`, `api`, `web` Nginx, & `cloudflared` Tunnel):
  1. Salin `docker/.env.example` menjadi `docker/.env`, isi `CLOUDFLARE_TUNNEL_TOKEN`, password DB, JWT secret, dan `CORS_ALLOWED_ORIGINS`.
  2. Di dashboard Cloudflare Zero Trust, arahkan *Public Hostname* tunnel ke `http://web:80`.
  3. Jalankan `docker compose -f docker/compose.yml --env-file docker/.env up -d --build`.
- Ekstraksi shapefile BIG 50K (`data/maps/KAB_LANGSA`) untuk 5 gampong sasaran (`Sidodadi` sebagai titik kumpul, `Sidorejo`, `Pondok Pabrik`, `Pondok Keumuning`, `Sungai Pauh`): `python apps/backend/scripts/extract_big_langsa.py`
- Status modul backend: `health`, `auth` (access + refresh token rotation), `rbac`, `users`, `gampong` (termasuk rekap bulanan & parameter manual SDGs), `layers` (hierarki kategori indikator, indikator kustom poligon/pinpoint/garis, fitur spasial, & import GeoJSON), `evacuation` (snapshot lokasi evakuasi), `infrastructure` (rencana infrastruktur ke depan), dan `media` sudah aktif; `importer` CSV/XLSX masih scaffold (`501`).
- Antarmuka frontend: Public Viewer baca-saja (`/public`) dengan legenda hierarki & peta 2D/3D Kota Langsa, serta Dashboard Petugas multi-halaman (`/admin/*`) lengkap dengan Studio Digitasi Peta (`Poligon`, `Pinpoint`, `Garis`).
