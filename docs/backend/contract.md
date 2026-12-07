# Kontrak REST API & RBAC — Infografis Gampong Kota Langsa

Dokumen ini menjadi perjanjian (*source of truth*) antara frontend (`apps/frontend`) dan backend (`apps/backend`), sekaligus spesifikasi target jika backend suatu saat di-porting ke PHP (Laravel / CodeIgniter 4).

## 1. Konvensi Umum & Model Akses (Auth-Only + RBAC Dinamis)

- **Base URL:** `/api/v1` (saat dev melalui Vite proxy ke `http://localhost:8080/api/v1`).
- **Model Akses:** **Public Read-Only Viewer + Protected Write/Admin RBAC.** Endpoint baca publik (`/api/v1/health`, `/api/v1/bootstrap`, `GET /api/v1/gampong`, `GET /api/v1/gampong/boundaries`, `GET /api/v1/gampong/{slug}`, `GET /api/v1/layers/{layerSlug}/features`, `GET /api/v1/media/{mediaId}/file`, `GET /api/v1/evacuation-snapshots`, `GET /api/v1/infrastructure-plans`) dapat diakses tanpa login menggunakan `OptionalAuthJWT` (hanya menampilkan gampong `status = 'active'` bagi publik). Seluruh endpoint mutasi (`POST`/`PUT`/`DELETE`), draft gampong (`gampong:read_draft`), manajemen user/RBAC, serta import wajib menyertakan header `Authorization: Bearer <access_token>`.
- **Model RBAC:** Penegakan akses memakai **Permission Code** (bukan nama role hardcoded). Admin dapat membuat/mengubah `roles` dan memilih kombinasi `permissions` untuk tiap role secara dinamis.
- **Format Body:** `application/json` (kecuali endpoint upload/import menggunakan `multipart/form-data`).
- **Format Waktu:** ISO 8601 UTC (`2026-05-24T00:00:00Z`) atau tanggal `YYYY-MM-DD`.

### Daftar Master Permission (`permissions`)

| Permission Code | Grup UI | Cakupan Izin |
| :--- | :--- | :--- |
| `map:read` | Peta & Gampong | Melihat peta, lapisan aktif, profil gampong `active`, statistik, SDGs, indikator, snapshot evakuasi, rencana infrastruktur, & galeri media |
| `gampong:read_draft` | Peta & Gampong | Melihat gampong berstatus `draft` di daftar/detail |
| `gampong:write` | Peta & Gampong | Tambah & ubah profil gampong, statistik, SDGs & parameter manual bulanan, indikator, serta upload/hapus media |
| `gampong:delete` | Peta & Gampong | Menghapus data master gampong |
| `layers:manage` | Lapisan Peta | Membuat, mengedit, mengurutkan, & menghapus kategori/layer peta (`map_layers`) |
| `features:write` | Lapisan Peta | Tambah, ubah, hapus titik/kotak abrasi/poligon fitur peta (`map_features`) |
| `evacuation:write` | Evakuasi & Snapshot | Membuat, mengubah, menghapus snapshot lokasi & rute evakuasi (`evacuation_snapshots`) |
| `infrastructure:write` | Infrastruktur | Membuat, mengubah, menghapus database rencana infrastruktur ke depan (`infrastructure_plans`) |
| `imports:run` | Import Data | Upload & jalankan import CSV/XLSX/GeoJSON serta lihat riwayat `import_logs` |
| `users:manage` | Pengguna & RBAC | Kelola akun user, aktif/nonaktif, reset password, & tetapkan role user |
| `roles:manage` | Pengguna & RBAC | Tambah, edit, hapus role serta ubah hak akses (`permissions`) milik role |

### Format Response Standar

**Sukses (Data Tunggal / Objek):**
```json
{
  "success": true,
  "message": "OK",
  "data": {}
}
```

**Sukses (Daftar dengan Pagination):**
```json
{
  "success": true,
  "message": "OK",
  "data": [],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total_items": 5,
    "total_pages": 1
  }
}
```

**Error:**
```json
{
  "success": false,
  "message": "Validasi gagal",
  "errors": {
    "tahun": ["Tahun wajib diisi dan berupa angka 4 digit"]
  }
}
```

### Status Code yang Digunakan
- `200 OK`: Berhasil membaca/memperbarui/menghapus data.
- `201 Created`: Berhasil membuat resource baru.
- `400 Bad Request`: Format JSON/query tidak valid.
- `401 Unauthorized`: Token tidak ada, tidak valid, atau kedaluwarsa.
- `403 Forbidden`: Pengguna tidak memiliki permission yang disyaratkan endpoint.
- `404 Not Found`: Data/slug tidak ditemukan.
- `409 Conflict`: Konflik state (mis. menghapus role yang masih dipakai oleh user atau role sistem).
- `422 Unprocessable Entity`: Validasi field gagal (sertakan objek `errors`).
- `500 Internal Server Error`: Kesalahan internal server.

---

## 2. Health & Autentikasi

### 2.1 Health Check (Tanpa Auth)
`GET /api/v1/health`

**Response `200`:**
```json
{
  "success": true,
  "message": "OK",
  "data": {
    "status": "healthy",
    "database": "connected",
    "latest_data_date": "2026-05-24",
    "server_time": "2026-11-22T02:20:00Z"
  }
}
```

### 2.2 Login (Tanpa Auth)
`POST /api/v1/auth/login`

**Request Body:**
```json
{
  "email": "admin.fst@unsam.ac.id",
  "password": "********"
}
```

**Response `200`:**
```json
{
  "success": true,
  "message": "Login berhasil",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "token_type": "Bearer",
    "expires_in": 900,
    "expires_at": "2026-11-22T02:35:00Z",
    "refresh_expires_at": "2026-11-29T02:20:00Z",
    "user": {
      "id": 1,
      "name": "Admin FST",
      "email": "admin.fst@unsam.ac.id",
      "role": {
        "id": 1,
        "slug": "admin",
        "name": "Super Admin"
      },
      "permissions": [
        "map:read",
        "gampong:read_draft",
        "gampong:write",
        "gampong:delete",
        "layers:manage",
        "features:write",
        "evacuation:write",
        "infrastructure:write",
        "imports:run",
        "users:manage",
        "roles:manage"
      ]
    }
  }
}
```

### 2.3 Refresh Token (Tanpa Access Token)
`POST /api/v1/auth/refresh`

Melakukan rotasi token: memvalidasi `refresh_token`, mencabut token lama di database, dan menerbitkan pasangan `access_token` + `refresh_token` baru.

**Request Body:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

**Response `200`:** Mengembalikan format `data` yang sama dengan `POST /api/v1/auth/login`.

### 2.4 Endpoint Auth Lainnya (Wajib Access Token)

| Method | Endpoint | Permission | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/auth/me` | Terautentikasi | Profil user aktif, `role`, dan array `permissions` terbaru dari DB |
| `PUT` | `/api/v1/auth/me` | Terautentikasi | Perbarui `name` & `email` akun sendiri (`409` jika email sudah dipakai akun lain) |
| `PUT` | `/api/v1/auth/password` | Terautentikasi | Ubah password akun sendiri, membatalkan seluruh access & refresh token aktif |
| `POST` | `/api/v1/auth/logout` | Terautentikasi | Mencabut langsung access token aktif (`jti`) + refresh token sesi terkait; body opsional `{ "refresh_token": "...", "all_devices": false }` |

---

## 3. Endpoint Peta & Profil Gampong (Read — Permission `map:read`)

Seluruh endpoint di bagian ini mewajibkan permission `map:read`. Jika pengguna **tidak** memiliki permission `gampong:read_draft`, backend otomatis menyaring hanya gampong dengan `status = 'active'`.

### 3.1 Bootstrap Awal Aplikasi
`GET /api/v1/bootstrap`

Mengembalikan `available_years`, `default_year`, `available_periods` (`[{ "tahun", "bulan" }]`), `kecamatan`, dan `layer_categories` flat beserta `parent_id`, `icon_key`, `description`, `sort_order`, serta daftar `layers` aktif (mencakup `geometry_type`, `description`, dan `default_attributes`). Frontend menyusun pohon hierarki legenda dari field `parent_id`.

### 3.1.1 Daftar Kategori & Sub-Kategori Indikator
`GET /api/v1/layer-categories` *(Publik — bebas login untuk viewer)*

Mengembalikan array datar seluruh kategori/sub-kategori (`id`, `parent_id`, `slug`, `nama`, `icon_key`, `description`, `sort_order`) berurutan.

### 3.2 Daftar & Pencarian Gampong
`GET /api/v1/gampong`

Query params opsional:
- `q` (string): Cari nama gampong/kecamatan.
- `kecamatan_id` (int): Filter per kecamatan.
- `kategori` (string): Filter tag kategori (mis. `Titik Kumpul & Permukiman`).
- `status` (string, butuh `gampong:read_draft`): Filter `active` atau `draft`.
- `page` & `per_page`: Default `page=1`, `per_page=100`.

Setiap item menyertakan `is_evacuation_hub` (`boolean`).

### 3.3 GeoJSON Batas Wilayah Gampong
`GET /api/v1/gampong/boundaries`

Query opsional: `?kecamatan_id=1`. Mengembalikan RFC 7946 `FeatureCollection` beserta `properties.is_evacuation_hub`.

### 3.4 Profil Lengkap Gampong (Panel Kanan UI)
`GET /api/v1/gampong/{slug}?tahun=2026&bulan=5`

Jika `tahun` / `bulan` tidak dikirim, backend menggunakan periode terbaru yang tersedia (`bulan` bernilai `0` untuk tahunan atau `1..12` untuk bulanan).

**Field penting:**
- `is_evacuation_hub` (`boolean`): `true` untuk gampong yang ditetapkan sebagai titik kumpul evakuasi (mis. `Gampong Sidodadi`).
- `tahun` (`int`), `bulan` (`int`) & `available_periods` (`[{ "tahun": 2026, "bulan": 5 }]`).
- Pada `sdg_scores[]`: tiap item menyertakan `score_source` (`"calculated"` | `"manual"`), `notes`, serta array `parameters[]` (`{ "id", "param_name", "param_value", "target_value", "unit", "notes" }`) hasil input form manual admin.

**Response `200` (ringkas):**
```json
{
  "success": true,
  "message": "OK",
  "data": {
    "id": 1,
    "slug": "gampong-sidodadi",
    "kode_gampong": "1174042001",
    "nama": "Gampong Sidodadi",
    "status": "active",
    "is_evacuation_hub": true,
    "kecamatan": { "id": 4, "nama": "Langsa Lama" },
    "kota": "Kota Langsa, Aceh",
    "kategori": "Titik Kumpul & Permukiman",
    "deskripsi": "Gampong sasaran PKM yang ditetapkan sebagai titik kumpul evakuasi utama.",
    "center": { "lat": 4.4616536, "lng": 97.9679661 },
    "tahun": 2026,
    "bulan": 5,
    "available_periods": [{ "tahun": 2026, "bulan": 5 }],
    "gallery": [],
    "sdg_scores": [
      {
        "code": "SDG-01",
        "title": "Desa Tanpa Kemiskinan",
        "icon_key": "sdg-1",
        "color_hex": "#E5243B",
        "score": 74.5,
        "score_source": "calculated",
        "notes": "Rekap Mei 2026",
        "parameters": [
          {
            "id": 1,
            "param_name": "Keluarga penerima bantuan tepat sasaran",
            "param_value": 149,
            "target_value": 200,
            "unit": "KK",
            "notes": "Pendataan geuchik Mei 2026"
          }
        ]
      }
    ],
    "statistics": {
      "luas_wilayah_km2": 3.45,
      "jumlah_penduduk": 3246,
      "kepala_keluarga": 812,
      "garis_pantai_km": 0,
      "ekosistem_mangrove_ha": 12.5,
      "sumber_data": "Survei Lapangan Mei 2026"
    },
    "key_indicators": [
      { "code": "tutupan_mangrove", "label": "Tutupan Vegetasi & RTH", "value": 72, "unit": "%", "color_key": "green" }
    ]
  }
}
```

### 3.5 Fitur Geospasial per Lapisan Peta
`GET /api/v1/layers/{layerSlug}/features`

Mengembalikan `{ "layer": { "slug", "nama", "color_hex", "icon_key" }, "feature_collection": FeatureCollection }` yang berisi GeoJSON fitur (`Point`, `LineString`, `Polygon`, `MultiPolygon`) pada lapisan tersebut. Setiap fitur membawa `properties` (`id`, `nama`, `deskripsi`, `gampong_slug`, `recorded_at`, dan objek `attributes` berisi field kustom seperti `kedalaman_cm`, `level_bahaya`, `jenis_mangrove`, `panjang_meter`, `rekomendasi`, dll.).

### 3.6 Akses File Media Terautentikasi
`GET /api/v1/media/{mediaId}/file`

Mengembalikan binary gambar setelah validasi Bearer token dan permission `map:read`.

---

## 4. Endpoint Pengelolaan Data (Mutasi Berbasis Permission)

### 4.1 Manajemen Gampong, Statistik, SDGs Bulanan, Indikator & Media

| Method | Endpoint | Permission | Keterangan |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/gampong` | `gampong:write` | Tambah gampong baru (beserta `is_evacuation_hub` & `boundary_geojson`) |
| `PUT` | `/api/v1/gampong/{id}` | `gampong:write` | Update profil gampong, `status`, `is_evacuation_hub`, & batas wilayah |
| `DELETE` | `/api/v1/gampong/{id}` | `gampong:delete` | Hapus gampong |
| `PUT` | `/api/v1/gampong/{id}/statistics` | `gampong:write` | Upsert statistik utama untuk periode `tahun` & `bulan` (`0..12`) |
| `PUT` | `/api/v1/gampong/{id}/sdgs` | `gampong:write` | Upsert skor & rincian **parameter manual** SDGs per periode `(tahun, bulan)`. Mendukung `score_source: "calculated"` (rata-rata `(param_value/target_value)*100`) atau `"manual"` (override skor langsung). |
| `PUT` | `/api/v1/gampong/{id}/indicators` | `gampong:write` | Upsert daftar indikator kunci untuk periode `tahun` & `bulan` (`0..12`) |
| `POST` | `/api/v1/gampong/{id}/media` | `gampong:write` | Upload foto galeri (`multipart/form-data`, <= 5 MB) |
| `DELETE` | `/api/v1/media/{mediaId}` | `gampong:write` | Hapus foto dari DB dan storage |

### 4.2 Manajemen Hierarki Kategori, Indikator Kustom & Fitur Spasial

| Method | Endpoint | Permission | Keterangan |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/layer-categories` | `layers:manage` | Buat kategori utama atau sub-kategori (`parent_id`) |
| `PUT` | `/api/v1/layer-categories/{id}` | `layers:manage` | Update kategori (termasuk validasi anti-siklus `parent_id`) |
| `DELETE` | `/api/v1/layer-categories/{id}` | `layers:manage` | Hapus kategori (`409 Conflict` jika masih punya sub-kategori atau indikator) |
| `GET` | `/api/v1/layers` | `layers:manage` atau `features:write` | Daftar seluruh layer beserta `description` & `default_attributes` |
| `GET` | `/api/v1/layers/{id}/features` | `layers:manage` atau `features:write` | Daftar fitur tabular (`AdminFeatureRecord`) di dalam layer tertentu |
| `POST` | `/api/v1/layers` | `layers:manage` | Buat indikator spasial kustom (`geometry_type`: `polygon`/`point`/`line`/`mixed`, `default_attributes`, warna) |
| `PUT` | `/api/v1/layers/{id}` | `layers:manage` | Ubah nama, kategori, tipe geometri, template atribut kustom, warna, status aktif |
| `DELETE` | `/api/v1/layers/{id}` | `layers:manage` | Hapus indikator |
| `POST` | `/api/v1/features` | `features:write` | Tambah fitur `Point` (pinpoint), `LineString` (jalan/drainase), atau `Polygon` (mangrove/abrasi) |
| `PUT` | `/api/v1/features/{id}` | `features:write` | Edit geometri/atribut fitur peta |
| `DELETE` | `/api/v1/features/{id}` | `features:write` | Hapus fitur peta |
| `POST` | `/api/v1/layers/{id}/import-geojson` | `imports:run` | Upload `.geojson` (`FeatureCollection` via multipart `file` atau body JSON; opsional `?replace=true`) |

### 4.3 Import CSV / Excel (`.xlsx`) *(Saat ini masih scaffold `501 Not Implemented`)*

| Method | Endpoint | Permission | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/imports/template/{type}` | `imports:run` | Unduh template (`statistics`, `sdgs`, `indicators`) |
| `POST` | `/api/v1/imports/{type}` | `imports:run` | `multipart/form-data`: `file`, `tahun`, `dry_run` (`true`/`false`) |
| `GET` | `/api/v1/imports/logs` | `imports:run` | Riwayat import |

### 4.4 Snapshot Lokasi Evakuasi (`evacuation_snapshots`)

| Method | Endpoint | Permission | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/evacuation-snapshots` | `map:read` | Daftar snapshot lokasi evakuasi (filter opsional `?gampong_id=&ahc_hazard_level=`) |
| `POST` | `/api/v1/evacuation-snapshots` | `evacuation:write` | Simpan snapshot lokasi evakuasi baru (`nama_lokasi`, `asal_lat`, `asal_lng`, `tujuan_nama`, `tujuan_lat`, `tujuan_lng`, `ahc_hazard_level`, `ahc_parameters`, `kedalaman_cm`, `route_geojson`, `periode_bulan`, `catatan`) |
| `PUT` | `/api/v1/evacuation-snapshots/{id}` | `evacuation:write` | Perbarui snapshot lokasi evakuasi |
| `DELETE` | `/api/v1/evacuation-snapshots/{id}` | `evacuation:write` | Hapus snapshot lokasi evakuasi |

### 4.5 Database Rencana Infrastruktur (`infrastructure_plans`)

| Method | Endpoint | Permission | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/infrastructure-plans` | `map:read` | Daftar rencana infrastruktur & tata ruang (filter opsional `?gampong_id=&status_rencana=`) |
| `POST` | `/api/v1/infrastructure-plans` | `infrastructure:write` | Tambah rencana infrastruktur baru |
| `PUT` | `/api/v1/infrastructure-plans/{id}` | `infrastructure:write` | Perbarui status/detail rencana infrastruktur |
| `DELETE` | `/api/v1/infrastructure-plans/{id}` | `infrastructure:write` | Hapus rencana infrastruktur |

---

## 5. Manajemen Peran (Role), Hak Akses (Permission) & Pengguna

### 5.1 Manajemen Role & Permission (`roles:manage`)

| Method | Endpoint | Permission | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/permissions` | `roles:manage` | Daftar master seluruh permission dikelompokkan per `{ group_name, permissions }` untuk checklist UI |
| `GET` | `/api/v1/roles` | `roles:manage` atau `users:manage` | Daftar seluruh role beserta jumlah user & ringkasan permissions |
| `GET` | `/api/v1/roles/{id}` | `roles:manage` | Detail 1 role beserta daftar `permission_codes` |
| `POST` | `/api/v1/roles` | `roles:manage` | Tambah role baru beserta daftar `permission_codes` |
| `PUT` | `/api/v1/roles/{id}` | `roles:manage` | Edit `name`, `description`, & sync daftar `permission_codes` role |
| `DELETE` | `/api/v1/roles/{id}` | `roles:manage` | Hapus role (`409 Conflict` jika `is_system = true` atau masih dipakai user) |

> **Proteksi Role Sistem (`is_system = true`):** Saat admin mengedit role `admin` (`is_system = true`), backend menolak penghapusan role (`409`) dan memastikan izin `users:manage` serta `roles:manage` tetap melekat agar admin tidak mengunci dirinya sendiri.

### 5.2 Manajemen User (`users:manage`)

| Method | Endpoint | Permission | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/users` | `users:manage` | Daftar akun pengguna (filter `role_id`, `is_active`, `q`) |
| `POST` | `/api/v1/users` | `users:manage` | Tambah akun baru (`name`, `email`, `password`, `role_id`) |
| `PUT` | `/api/v1/users/{id}` | `users:manage` | Ubah `name`, `role_id`, atau `is_active` |
| `PUT` | `/api/v1/users/{id}/reset-password` | `users:manage` | Reset password pengguna tertentu & batalkan seluruh access/refresh token aktif |
| `DELETE` | `/api/v1/users/{id}` | `users:manage` | Nonaktifkan/hapus akun (cegah admin menghapus dirinya sendiri) |
