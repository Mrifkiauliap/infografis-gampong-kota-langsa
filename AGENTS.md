# AGENTS.md — Panduan Kerja Agent & Developer

Dokumen ini menjadi panduan wajib bagi AI coding agent maupun developer sebelum menganalisis, mengubah kode, dan memperbarui dokumentasi pada repositori **Infografis Gampong Kota Langsa**.

---

## 1. Prinsip Kerja Utama

1. **Analisis Dulu, Kode Kemudian:**
   - Dilarang langsung mengubah kode sebelum memeriksa struktur modul terkait, skema database, query SQL (`sqlc`), serta dokumen kontrak yang berlaku.
   - Selalu cek file aktual yang relevan — jangan mengandalkan asumsi nama kolom, route, atau perilaku lama.
2. **Dokumentasi Selalu Sinkron:**
   - Setiap perubahan kode yang memengaruhi perilaku API, skema/migrasi database, RBAC, variabel environment, alur deployment, atau struktur repo **wajib diikuti pembaruan dokumentasi terkait pada giliran kerja yang sama**.
   - Jika suatu fitur masih berstatus scaffold (`501 Not Implemented`) atau belum diuji terhadap database live, catat statusnya secara jujur di dokumentasi dan laporan akhir.

---

## 2. Peta Dokumentasi Wajib Cek Sebelum Mengubah Kode

| Dokumen / Referensi | Fokus Isi | Kapan Wajib Dibaca |
| :--- | :--- | :--- |
| [README.md](README.md) | Struktur monorepo, tech stack, & perintah dasar dev | Saat orientasi proyek atau menambah direktori/modul baru |
| [docs/backend/architecture.md](docs/backend/architecture.md) | Modular Monolith (`handler` → `store`), Auth-Only + RBAC dinamis, Go-first & PHP-portable, geospasial tanpa PostGIS, serta standar logging `log/slog` | Sebelum menambah modul backend, mengubah auth/middleware, atau mengubah arsitektur/deploy |
| [docs/backend/database.md](docs/backend/database.md) & `apps/backend/migrations/*.sql` | ERD, spesifikasi tabel MySQL/MariaDB (`utf8mb4_unicode_ci`), indeks, dan seed awal | Sebelum mengubah query `sqlc`, menambah kolom/tabel, atau membuat migrasi baru |
| [docs/backend/contract.md](docs/backend/contract.md) | Endpoint, matrix permission RBAC, format envelope (`success`, `message`, `data`, `meta`, `errors`), dan contoh payload JSON | Sebelum mengubah route, status code, parameter query, validasi, atau response JSON |
| [docs/frontend/styling.md](docs/frontend/styling.md) & [docs/referensi.jpeg](docs/referensi.jpeg) | Panduan UI/styling dan referensi visual aplikasi | Sebelum membangun atau mengubah komponen/tampilan `apps/frontend` |
| [apps/backend/README.md](apps/backend/README.md) & [apps/backend/.env.example](apps/backend/.env.example) | Panduan operasional backend, CLI flags, dan daftar env vars | Sebelum mengubah konfigurasi `config.go`, mode debug, atau langkah menjalankan backend |

---

## 3. Aturan Teknis & Pitfall Spesifik Proyek

### 3.1 `sqlc` & Query SQL (`apps/backend/queries/*.sql`)
- **Jangan pernah mengedit manual** file hasil generate di `apps/backend/internal/database/sqlc/`.
- Setiap perubahan pada `apps/backend/queries/*.sql` wajib diikuti menjalankan `sqlc generate` dari direktori `apps/backend`.
- **Pitfall `sqlc` v1.31.1:** Hindari membungkus `sqlc.arg(...)` dengan `CAST(... AS CHAR) COLLATE ...` karena parser `sqlc` dapat gagal mengganti `sqlc.arg(...)` menjadi placeholder `?` dan memicu `Error 1305: FUNCTION sqlc.arg does not exist`. Gunakan perbandingan langsung (`kolom = sqlc.arg(...)`) dan pastikan hasil generate di `internal/database/sqlc/*.go` tidak menyisakan literal `sqlc.arg`.
- **Pitfall Filter `sql.NullString`:** Untuk parameter filter opsional berbasis `CAST(? AS CHAR) = '' OR kolom = ?` yang bertipe `sql.NullString` (karena kolomnya nullable), **jangan** gunakan `Valid: false` (`NULL`) saat filter kosong — selalu kirim `sql.NullString{String: val, Valid: true}` agar `'' = ''` bernilai `TRUE`, bukan `NULL` (*falsy*).

### 3.2 Kolasi MySQL 8 (`utf8mb4_unicode_ci`)
- Seluruh tabel memakai `COLLATE=utf8mb4_unicode_ci`.
- Koneksi DSN dinormalisasi oleh `normalizeDSN` di `apps/backend/internal/database/mysql.go` untuk menyetel `collation=utf8mb4_unicode_ci` bila `DB_DSN` tidak menentukannya, sehingga tidak terjadi `Error 1267 (Illegal mix of collations)` antara koneksi (`utf8mb4_0900_ai_ci`) dan kolom tabel.

### 3.3 Migrasi Database & Flag `--reset-db`
- Migrasi di-embed melalui `apps/backend/migrations/embed.go` (`0001_init`, `0002_seed`, `0003_token_revocation`, dst.).
- Setiap migrasi baru wajib memiliki pasangan `<nomor>_<nama>.up.sql` dan `<nomor>_<nama>.down.sql`.
- Jika migrasi baru mengubah DDL tabel, daftarkan file `.up.sql` tersebut di `apps/backend/sqlc.yaml` sebelum menjalankan `sqlc generate`.
- File `.down.sql` wajib menghapus/mengubah tabel anak lebih dulu sebelum tabel induk (*reverse foreign key*) agar `go run ./cmd/api --reset-db` (khusus non-production) tidak gagal dengan `Error 1451`.

### 3.4 Auth, Logout & RBAC Dinamis
- Seluruh endpoint selain `/api/v1/health`, `/api/v1/auth/login`, dan `/api/v1/auth/refresh` wajib berada di bawah middleware `AuthJWT`.
- `AuthJWT` memverifikasi signature token, klaim `typ = "access"`, status blacklist `jti` (`revoked_access_tokens`), `users.is_active`, serta `users.token_invalid_before`.
- Penegakan hak akses wajib memakai `middleware.RequirePermission("<kode>")` atau `RequireAnyPermission(...)` — **jangan** hardcode pengecekan nama role (`admin`, `operator`, dll.) di handler agar peran buatan admin di RBAC tetap berfungsi dinamis.

### 3.5 Error Handling, Logging (`log/slog`) & Keamanan
- **Jangan menelan error internal:** Seluruh error `500` pada handler dan middleware wajib dikirim via `response.InternalError(w, r, pesanPublik, err)` agar error asli tercatat ke terminal (`ERROR`) dengan `request_id` dan `source` (saat `APP_DEBUG=true`) tanpa membocorkan detail internal ke klien pada `APP_ENV=production`.
- Untuk respons penolakan `4xx` pada middleware/router (`401`, `403`, `404`, `405`), gunakan `response.ErrorWithAudit(w, r, status, pesan)` agar alasan penolakan tercatat pada log `WARN` di `RequestLogger`.
- Mode environment dikontrol lewat `APP_ENV` (`local` | `test` | `production`), `APP_DEBUG`, `LOG_LEVEL`, dan `LOG_FORMAT` (`text` di `local`/`test`, `json` di `production`).
- **Keamanan Secret:** Dilarang mencatat password, header `Authorization`, token mentah, atau `DB_DSN` password ke log, dan dilarang membaca/mendump isi file `.env` jika tidak diperlukan secara eksplisit.

---

## 4. Matriks Kewajiban Update Dokumentasi (Post-Change Sync)

| Jenis Perubahan Kode | Dokumen yang Wajib Diperbarui |
| :--- | :--- |
| Tambah/ubah/hapus endpoint, query params, header auth, status code, atau payload JSON | [docs/backend/contract.md](docs/backend/contract.md) |
| Tambah/ubah permission RBAC atau aturan role sistem | [docs/backend/contract.md](docs/backend/contract.md) & [docs/backend/architecture.md](docs/backend/architecture.md) |
| Tambah/ubah tabel, kolom, relasi, indeks, migrasi, atau seed data | [docs/backend/database.md](docs/backend/database.md) |
| Ubah struktur folder `apps/backend`, stack, middleware logging, strategi upload/geospasial, atau deployment | [docs/backend/architecture.md](docs/backend/architecture.md) & [apps/backend/README.md](apps/backend/README.md) |
| Tambah/ubah environment variable baru di `config.go` atau `docker/compose.yml` | [apps/backend/.env.example](apps/backend/.env.example), [apps/backend/README.md](apps/backend/README.md), & [docs/backend/architecture.md](docs/backend/architecture.md) |
| Tambah/ubah struktur root monorepo, perintah utama, atau status modul aktif | [README.md](README.md) |
| Ubah design tokens, layout, atau panduan UI di `apps/frontend` | [docs/frontend/styling.md](docs/frontend/styling.md) |

---

## 5. Checklist Validasi Sebelum Menyatakan Selesai

### Backend (`apps/backend`)
1. Jika ada perubahan `.sql` di `queries/` atau DDL migrasi: jalankan `sqlc generate` dan pastikan tidak ada sisa `sqlc.arg` di `internal/database/sqlc/*.go`.
2. Jalankan `go vet ./...`.
3. Jalankan `go test -count=1 ./...` dan pastikan seluruh unit test lulus (tambahkan test untuk bugfix atau aturan bisnis baru).
4. Jalankan `go build ./...` untuk memastikan seluruh package terkompilasi tanpa error.

### Frontend (`apps/frontend`)
1. `npm run type-check`
2. `npm run lint`
3. `npm run test:unit`
4. `npm run build`

### Sinkronisasi Akhir
- Pastikan seluruh dokumen pada Section 4 yang terdampak perubahan sudah diperbarui dan diverifikasi.
