# Arsitektur Backend — Infografis Gampong Kota Langsa

Dokumen ini menjelaskan rancangan arsitektur backend untuk aplikasi **Infografis & Sistem Informasi Geospasial Gampong Kota Langsa** (mengacu pada referensi antarmuka di `docs/referensi.jpeg`).

## 1. Tujuan, Model Akses & RBAC Sederhana

Aplikasi ini bersifat **auth-only (wajib login)** — bukan portal publik terbuka — dengan **RBAC (Role-Based Access Control) dinamis sederhana**:

- **Permission (Hak Akses) bersifat tetap di sistem** (di-seed sesuai fitur/endpoint yang ada di kode, misalnya `map:read`, `gampong:write`, `imports:run`, `roles:manage`).
- **Role (Peran) bersifat dinamis**: admin dapat **membuat peran baru, mengedit nama/deskripsi peran, serta mencentang/mengubah kombinasi hak akses** untuk tiap peran melalui panel admin.
- **1 User memiliki 1 Role** (`users.role_id`), sehingga struktur tetap sederhana, mudah dipahami di UI admin, dan mudah di-porting ke PHP.

### Role Bawaan Awal (Seed)

| Role Bawaan | `is_system` | Deskripsi & Hak Akses Default |
| :--- | :---: | :--- |
| **`admin`** (Super Admin) | `true` | Memegang seluruh permission termasuk `users:manage` dan `roles:manage`. Tidak dapat dihapus agar akses manajemen sistem tidak terkunci. |
| **`staff-pemerintah`** (Staf Pemerintah Kota) | `false` | Mengelola hierarki indikator (`layers:manage`), data gampong, fitur peta, snapshot evakuasi, rencana infrastruktur, dan import (`0008`). |
| **`petugas`** (Petugas Lapangan) | `false` | Input survei lapangan, digitasi peta, statistik/SDGs, evakuasi, infrastruktur, dan import dataset (`0008`). |
| **`perangkat-gampong`** (Perangkat Gampong) | `false` | Pembaruan profil gampong, statistik/SDGs bulanan, galeri, fitur peta, dan snapshot evakuasi (`0008`). |
| **`operator`** (Operator Data) | `false` | Penginput/editor lintas data gampong, fitur peta, evakuasi, infrastruktur, dan import dataset. |
| **`viewer`** (Viewer) | `false` | Akun peninjau terautentikasi baca-saja (`map:read`) + pengaturan akun sendiri (`/auth/me`, `/auth/password`). |

---

## 2. Prinsip Desain: "Go-First, PHP-Portable"

Project ini dirancang untuk dibangun menggunakan **Golang** (ringan di VPS seperti Domainesia/Hostinger sekaligus sarana belajar), namun tetap **aman jika sewaktu-waktu harus dipindahkan ke hosting kampus yang hanya menyediakan cPanel PHP + MySQL**.

Aturan arsitektur yang wajib dijaga:

1. **Pemisahan Total Frontend & Backend:**
   - `apps/frontend` (Vue SPA) di-build menjadi file static (`dist/`) dan **tidak** dibundel ke dalam binary Go (`embed.FS`).
   - Seluruh komunikasi memakai kontrak JSON di `docs/backend/contract.md`.
2. **Stateless JWT + Pencabutan Token & RBAC Berbasis Database:**
   - Autentikasi menggunakan pasangan `access_token` (JWT singkat, 15 menit) dan `refresh_token` (rotasi di tabel `refresh_tokens`, ditautkan lewat `sid` / `session_id`).
   - Middleware `AuthJWT` memverifikasi signature JWT, memastikan klaim `typ = "access"`, mengecek blacklist `jti` (`revoked_access_tokens`), serta memuat `role`, `permissions`, dan `token_invalid_before` terbaru dari database per request. Dengan cara ini:
     - Perubahan hak akses oleh admin **langsung berlaku seketika**.
     - Logout langsung mencabut access token (`jti`) dan refresh token sesi terkait.
     - Ganti/reset password langsung membatalkan seluruh sesi sebelumnya via `token_invalid_before`.
   - Tabel `roles`, `permissions`, `role_permissions`, `refresh_tokens`, dan `revoked_access_tokens` memakai SQL standar sehingga mudah diterapkan ulang di Laravel atau CodeIgniter 4.
3. **Database MySQL / MariaDB Standar:**
   - Sejak tahap pengembangan Go sudah memakai **MySQL 8.0 / MariaDB 10.6+** (via Docker).
   - Tidak memakai fitur khusus PostgreSQL/PostGIS (`JSONB`, array column, fungsi spasial khusus) agar database bisa langsung diekspor-impor (`.sql`) ke cPanel phpMyAdmin.
4. **Parser Import & Storage Terisolasi:**
   - Pembacaan CSV/Excel dan penyimpanan upload gambar dipisahkan di service tersendiri agar mudah diganti jika suatu saat di-porting ke Laravel (`PhpSpreadsheet`) atau CodeIgniter 4.

---

## 3. Rekomendasi Tech Stack (Golang)

| Komponen | Pilihan Rekomendasi | Alasan |
| :--- | :--- | :--- |
| **Bahasa & Runtime** | Go 1.26+ | Binary tunggal ringan (~15 MB), pemakaian RAM rendah di VPS murah. |
| **HTTP Router** | `go-chi/chi/v5` | Ringan, idiomatik, 100% kompatibel dengan `net/http` standar Go. |
| **Database Driver & Query** | `go-sql-driver/mysql` + `sqlc` | Menulis SQL murni yang aman dan cepat tanpa magic ORM berat; `sqlc` menghasilkan kode Go yang type-safe. |
| **Migrasi Skema** | Embedded SQL (`migrations/embed.go`) | File `.up.sql`/`.down.sql` di-embed ke binary dan dijalankan otomatis saat startup (`AUTO_MIGRATE=true`) dengan tabel pelacak `schema_migrations`, atau di-reset lewat flag `--reset-db`. |
| **Validasi Request** | Validasi DTO eksplisit | Validasi field di handler untuk menghasilkan error `422` per-field yang konsisten tanpa dependensi reflection berat. |
| **Auth & RBAC** | `golang-jwt/jwt/v5` + `bcrypt` | Access + Refresh token rotation (`refresh_tokens`), pencabutan logout (`revoked_access_tokens`), `token_invalid_before`, dan middleware `RequirePermission("...")`. |
| **Import Data** | `encoding/json` (+ rencana `csv`/`excelize`) | Import GeoJSON per layer sudah aktif; import massal CSV/XLSX disiapkan di modul `importer`. |
| **Konfigurasi** | `joho/godotenv` + Env Vars | Mengikuti 12-Factor App (`APP_ENV=local|test|production`, `APP_DEBUG`) agar mudah pindah antara lokal, Docker VPS, dan server kampus. |
| **Logging & Error Tracking** | Go `log/slog` | Structured logging (`DEBUG`, `INFO`, `WARN`, `ERROR`, plus panic stack trace). Format `text` di `local`/`test` dan `json` di `production`; `4xx` dicatat `WARN`, `5xx`/panic dicatat `ERROR` tanpa membocorkan error internal ke klien pada `production`. |

---

## 4. Arsitektur Layer & Struktur Folder `apps/backend`

Gunakan pola **Modular Monolith** sederhana (`handler` → `service` → `store/repository`) tanpa lapisan abstraksi berlebihan:

```text
apps/backend/
├── cmd/
│   └── api/
│       └── main.go                  # Entrypoint HTTP server, wiring dependencies, graceful shutdown
├── internal/
│   ├── config/                      # Load & validasi env (APP_ENV, APP_DEBUG, LOG_*, DB_DSN, JWT_*, CORS)
│   ├── database/                    # Koneksi *sql.DB, auto-migrate/reset, & generated code sqlc/
│   ├── logger/                      # Setup global slog (text untuk local/test, json untuk production)
│   ├── middleware/                  # CORS, RequestLogger (INFO/WARN/ERROR), Recoverer (panic), AuthJWT, RequirePermission
│   ├── response/                    # Wrapper JSON standar, ErrorWithAudit, InternalError (log + safe 500)
│   ├── server/                      # Central chi router (router.go)
│   └── modules/
│       ├── health/                  # Health check & status koneksi DB
│       ├── auth/                    # Login, refresh rotation, /auth/me, ubah password, logout
│       ├── rbac/                    # CRUD roles, assign/sync permissions, list master permissions
│       ├── users/                   # Manajemen akun pengguna & penetapan role_id
│       ├── gampong/                 # Bootstrap, profil gampong, boundaries, statistik, SDGs + parameter manual bulanan, indikator
│       ├── layers/                  # Hierarki kategori indikator, indikator kustom, fitur spasial, & import GeoJSON
│       ├── evacuation/              # Snapshot lokasi evakuasi & kelas bahaya AHC pluggable
│       ├── infrastructure/          # Database rencana infrastruktur & tata ruang ke depan
│       ├── media/                   # Upload, serve terautentikasi, & hapus foto galeri gampong
│       └── importer/                # (Scaffold 501) Import CSV/XLSX
├── migrations/                      # File SQL up/down & embed.go (0001..0008)
├── queries/                         # Query SQL mentah untuk sqlc
├── scripts/                         # Utilitas ekstrak shapefile BIG 50K (data/maps/KAB_LANGSA)
├── storage/
│   └── uploads/                     # Penyimpanan privat file gambar galeri (volume Docker)
├── .air.toml                        # Konfigurasi hot-reload dev (air)
├── .env.example
├── sqlc.yaml
├── go.mod
└── Dockerfile
```

### Alur Permintaan (Request Flow)

```mermaid
flowchart LR
    Client["Vue 3 SPA (apps/frontend)"] -->|"HTTP /api/v1/*"| Proxy["Caddy / Nginx"]
    Proxy -->|"Static dist/ (Login UI)"| Client
    Proxy -->|"Reverse Proxy :8080"| Router["chi Router"]
    Router --> AuthMW["AuthJWT + Load Permissions"]
    AuthMW --> PermMW["RequirePermission(code)"]
    PermMW --> Handler["Module Handler (Validasi Input)"]
    Handler --> Service["Module Service (Aturan Bisnis)"]
    Service --> Store["sqlc / SQL Queries"]
    Store --> DB[("MySQL / MariaDB")]
    Service --> Storage["Private Storage (storage/uploads)"]
```

---

## 5. Strategi Penanganan Data Geospasial (Tanpa PostGIS)

Mengacu pada `docs/referensi.jpeg`, kebutuhan geospasial aplikasi terdiri dari:
1. **Batas Wilayah Gampong (Polygon / MultiPolygon)** untuk klik & highlight profil gampong.
2. **Zona Lapisan Risiko & Ekosistem (Polygon / MultiPolygon)** seperti *Risiko Abrasi*, *Risiko Banjir*, *Risiko Rob*, *Biodiversitas*, *Mangrove*, dan *Rencana Tata Ruang*.
3. **Titik Pantau & Lokasi POI (Point)** seperti *Titik Pantau Kualitas Air*, *Infrastruktur*, dan *Prototipe Teknologi Biomassa*.

Untuk menjaga performa sekaligus kesederhanaan tanpa PostGIS:
- Koordinat titik pusat gampong (`center_lat`, `center_lng`) dan titik POI (`latitude`, `longitude`) disimpan sebagai `DECIMAL(10,7)` agar bisa difilter/di-query langsung lewat SQL biasa.
- Geometri polygon/garis disimpan sebagai GeoJSON geometry string pada kolom `LONGTEXT` di tabel `gampong` dan `map_features`, lalu dirangkai oleh backend menjadi `FeatureCollection` GeoJSON standar RFC 7946.
- File mentah hasil olahan tim data disimpan terlebih dahulu di folder `data/` sebelum di-seed atau di-import melalui panel admin.
- Untuk optimasi frontend setelah login, endpoint `GET /api/v1/gampong/boundaries` dan `GET /api/v1/layers/{slug}/features` dilengkapi header `Cache-Control: private` / `ETag`.

---

## 6. Keamanan, Penegakan Permission & Proteksi Aset

1. **Auth-Only by Default:**
   - Hanya `GET /api/v1/health`, `POST /api/v1/auth/login`, dan `POST /api/v1/auth/refresh` yang terbuka tanpa access token.
   - Seluruh endpoint lain berada di bawah grup middleware `AuthJWT` (memastikan klaim `typ = "access"` agar refresh token tidak dapat dipakai sebagai Bearer token).
2. **Penegakan RBAC Berbasis Permission:**
   - Endpoint dilindungi oleh `RequirePermission("<permission_code>")` — bukan mengecek nama role secara hardcoded — sehingga role baru buatan admin langsung berfungsi sesuai checklist permission yang dipilih.
   - Role bawaan `admin` (`is_system = true`) diproteksi di layer service agar tidak dapat dihapus dan permission inti (`roles:manage`, `users:manage`) tidak dapat dicabut dari `admin`.
   - Saat login dan `GET /api/v1/auth/me`, backend mengembalikan objek `role` dan array `permissions` agar frontend Vue tahu menu/tombol mana yang perlu ditampilkan.
3. **Proteksi File Media (Foto Galeri):**
   - Karena sistem bersifat auth-only, folder `storage/uploads/` **tidak** diekspos langsung oleh web server secara publik.
   - Foto diakses melalui endpoint backend `GET /api/v1/media/{mediaId}/file` (terproteksi JWT + permission `map:read`).
4. **Validasi Upload & SQL:**
   - Batasi ukuran upload (gambar maks 5 MB, CSV/XLSX/GeoJSON maks 10 MB), cek MIME type aktual dari isi file, simpan dengan nama UUID acak.
   - Seluruh query SQL memakai parameterized query melalui `sqlc`.
5. **CORS:** Konfigurasi origin yang diizinkan melalui env `CORS_ALLOWED_ORIGINS`.

---

## 7. Strategi Deployment & Jalur Darurat cPanel

### Skenario A — VPS / Docker + Cloudflare Tunnel [Utama]
File `docker/compose.yml` menjalankan 4 layanan terintegrasi di jaringan internal Docker (tanpa mengekspos port `80`, `8080`, maupun `3306` ke host):
- `db`: MariaDB 10.11 (`utf8mb4_unicode_ci`, tanpa mount `initdb.d` agar migrasi dikontrol penuh oleh `api` lewat `AUTO_MIGRATE=true`).
- `api`: Binary Go API (internal `:8080`) dengan volume `backend_uploads` dan auto-bootstrap admin awal (`BOOTSTRAP_ADMIN_*`).
- `web`: Nginx (internal `:80`) melayani static build `apps/frontend` (`/`) dan reverse proxy `/api/` ke `http://api:8080/api/` (limit upload `15m`).
- `cloudflared`: Cloudflare Tunnel (`cloudflare/cloudflared:latest`) memakai `CLOUDFLARE_TUNNEL_TOKEN` dari file env Docker; arahkan Public Hostname di dashboard Cloudflare Zero Trust ke `http://web:80`.

### Skenario B — Migrasi Darurat ke cPanel Shared Hosting (PHP Only)
Jika kebijakan kampus mewajibkan hosting di cPanel tanpa akses Docker/binary:
1. Export database MySQL/MariaDB dari VPS dan import ke MySQL cPanel via phpMyAdmin.
2. Build `apps/frontend` (`npm run build`) dan upload isi `dist/` ke `public_html/`.
3. Implementasikan ulang kontrak endpoint pada `docs/backend/contract.md` menggunakan **CodeIgniter 4** atau **Laravel** (API-only) pada subfolder `/api` dengan `.htaccess` routing, menggunakan tabel `roles`, `permissions`, dan `role_permissions` yang sama persis.
4. Simpan `storage/uploads/` di luar `public_html/` (atau blokir akses langsung via `.htaccess`) dan layani lewat controller `/api/v1/media/{mediaId}/file` setelah cek auth + permission.
