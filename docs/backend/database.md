# Skema Database — Infografis Gampong Kota Langsa

Dokumen ini mendefinisikan struktur basis data relasional untuk aplikasi **auth-only dengan RBAC dinamis sederhana** (admin dapat menambah dan mengubah peran serta hak akses) guna mendukung peta interaktif, lapisan tematik, profil gampong, galeri, skor SDGs Desa, statistik utama, indikator kunci, serta manajemen pengguna.

## 1. Standar & Konvensi Database

- **Engine:** MySQL 8.0+ atau MariaDB 10.6+ (InnoDB, charset `utf8mb4`, collation `utf8mb4_unicode_ci`).
- **Kompatibilitas Lintas Stack:** Tidak memakai ekstensi khusus PostgreSQL/PostGIS (`JSONB`, array, `SERIAL`, `RETURNING` non-standar) sehingga kompatibel penuh untuk `sqlc` di Go maupun migrasi ke Laravel/CodeIgniter 4 di cPanel.
- **Konvensi Penamaan:**
  - Tabel & kolom memakai `snake_case`.
  - Primary key memakai `BIGINT UNSIGNED AUTO_INCREMENT`.
  - Timestamp memakai `DATETIME` dalam UTC (`created_at`, `updated_at`).
  - Kolom GeoJSON memakai tipe `LONGTEXT` agar aman di seluruh versi MySQL/MariaDB (termasuk shared hosting), dengan validasi JSON di layer aplikasi.

---

## 2. Entity Relationship Diagram (ERD)

```mermaid
erDiagram
    roles ||--o{ users : "dimiliki_oleh"
    roles ||--o{ role_permissions : "memiliki"
    permissions ||--o{ role_permissions : "diberikan_ke"
    users ||--o{ refresh_tokens : "memiliki"
    users ||--o{ revoked_access_tokens : "mencabut"
    users ||--o{ import_logs : "melakukan"
    kecamatan ||--o{ gampong : "memiliki"
    gampong ||--o{ gampong_media : "memiliki"
    gampong ||--o{ gampong_statistics : "memiliki"
    gampong ||--o{ gampong_sdg_scores : "memiliki"
    sdg_goals ||--o{ gampong_sdg_scores : "dirujuk"
    gampong ||--o{ gampong_sdg_parameters : "memiliki"
    sdg_goals ||--o{ gampong_sdg_parameters : "dirujuk"
    gampong ||--o{ gampong_indicators : "memiliki"
    gampong ||--o{ evacuation_snapshots : "menyimpan"
    gampong ||--o{ infrastructure_plans : "merencanakan"
    map_layer_categories ||--o{ map_layers : "mengelompokkan"
    map_layers ||--o{ map_features : "memiliki"
    gampong ||--o{ map_features : "terkait_opsional"
```

---

## 3. Spesifikasi Tabel

### 3.1 `roles` (Peran Pengguna — Dinamis oleh Admin)
Menyimpan daftar peran. Admin dapat menambah peran baru (mis. `peneliti`, `koordinator-desa`) atau mengubah nama & hak akses peran non-sistem.

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID role |
| `slug` | `VARCHAR(60)` | NOT NULL, UNIQUE | Identifier unik (mis. `admin`, `operator`, `viewer`) |
| `name` | `VARCHAR(100)` | NOT NULL | Nama tampilan role (mis. `Super Admin`, `Operator Data`) |
| `description` | `VARCHAR(255)` | NULL | Penjelasan singkat cakupan peran |
| `is_system` | `TINYINT(1)` | NOT NULL, DEFAULT `0` | `1` untuk role inti (`admin`) agar tidak dapat dihapus |
| `created_at` | `DATETIME` | NOT NULL | Waktu dibuat |
| `updated_at` | `DATETIME` | NOT NULL | Waktu diubah |

---

### 3.2 `permissions` (Master Hak Akses Sistem)
Menyimpan daftar izin granular yang tersedia pada aplikasi (di-seed dari migrasi agar sinkron dengan middleware backend).

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID permission |
| `code` | `VARCHAR(80)` | NOT NULL, UNIQUE | Kode izin yang dicek kode backend (mis. `gampong:write`) |
| `name` | `VARCHAR(120)` | NOT NULL | Label ramah pengguna untuk UI checklist admin |
| `group_name` | `VARCHAR(60)` | NOT NULL | Grup tampilan di UI (mis. `Peta & Gampong`, `RBAC`) |
| `description` | `VARCHAR(255)` | NULL | Penjelasan efek izin |

---

### 3.3 `role_permissions` (Relasi Peran & Hak Akses)
Tabel pivot yang menghubungkan setiap `role` dengan `permissions` yang dipilih admin.

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `role_id` | `BIGINT UNSIGNED` | PK, FK -> `roles.id` ON DELETE CASCADE | ID role |
| `permission_id` | `BIGINT UNSIGNED` | PK, FK -> `permissions.id` ON DELETE CASCADE | ID permission |

---

### 3.4 `users` (Akun Pengguna)
Menyimpan seluruh akun pengguna aplikasi dengan relasi ke 1 role (`role_id`).

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID user |
| `role_id` | `BIGINT UNSIGNED` | FK -> `roles.id` ON DELETE RESTRICT, NOT NULL | Peran aktif pengguna |
| `name` | `VARCHAR(120)` | NOT NULL | Nama lengkap pengguna |
| `email` | `VARCHAR(191)` | NOT NULL, UNIQUE | Email login |
| `password_hash` | `VARCHAR(255)` | NOT NULL | Hash bcrypt |
| `is_active` | `TINYINT(1)` | NOT NULL, DEFAULT `1` | `0` menonaktifkan login akun tanpa menghapus riwayat audit |
| `last_login_at` | `DATETIME` | NULL | Waktu login terakhir |
| `token_invalid_before` | `DATETIME(6)` | NULL | Access token yang terbit sebelum timestamp ini ditolak (saat ganti/reset password atau logout semua perangkat) |
| `created_at` | `DATETIME` | NOT NULL | Waktu dibuat |
| `updated_at` | `DATETIME` | NOT NULL | Waktu diubah |

---

### 3.4.1 `refresh_tokens` (Penyimpanan Hash Refresh Token)
Menyimpan hash SHA-256 refresh token untuk mendukung rotasi token, pencabutan per sesi saat logout, dan pembatalan sesi saat ganti password.

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID record token |
| `user_id` | `BIGINT UNSIGNED` | FK -> `users.id` ON DELETE CASCADE, NOT NULL | Pemilik token |
| `session_id` | `CHAR(32)` | INDEX, NULL | ID sesi untuk menautkan pasangan access + refresh token |
| `token_hash` | `CHAR(64)` | NOT NULL, UNIQUE | SHA-256 hex dari refresh JWT |
| `expires_at` | `DATETIME` | NOT NULL | Batas masa berlaku token |
| `revoked_at` | `DATETIME` | NULL | Terisi jika token sudah di-rotate / logout |
| `created_at` | `DATETIME` | NOT NULL | Waktu penerbitan |

---

### 3.4.2 `revoked_access_tokens` (Blacklist JTI Access Token)
Menyimpan `jti` access token yang dicabut saat `POST /api/v1/auth/logout` hingga waktu `expires_at` terlewati.

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `jti` | `CHAR(32)` | PK | JWT ID unik dari access token |
| `user_id` | `BIGINT UNSIGNED` | FK -> `users.id` ON DELETE CASCADE, NOT NULL | Pemilik token |
| `expires_at` | `DATETIME` | INDEX, NOT NULL | Waktu kedaluwarsa alami access token (untuk pembersihan otomatis) |
| `revoked_at` | `DATETIME` | NOT NULL | Waktu logout |

---

### 3.5 `kecamatan`
Master wilayah kecamatan di Kota Langsa (Langsa Barat, Langsa Kota, Langsa Lama, Langsa Baro, Langsa Timur).

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID kecamatan |
| `kode_kecamatan` | `VARCHAR(20)` | NOT NULL, UNIQUE | Kode Kemendagri / BPS |
| `nama` | `VARCHAR(120)` | NOT NULL | Nama kecamatan |
| `created_at` | `DATETIME` | NOT NULL | Waktu dibuat |
| `updated_at` | `DATETIME` | NOT NULL | Waktu diubah |

---

### 3.6 `gampong` (Profil Utama Desa/Gampong)
Entitas pusat untuk informasi profil gampong dan geometri batas wilayahnya.

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID gampong |
| `kecamatan_id` | `BIGINT UNSIGNED` | FK -> `kecamatan.id`, NOT NULL | Kecamatan induk |
| `kode_gampong` | `VARCHAR(20)` | NOT NULL, UNIQUE | Kode wilayah Kemendagri/BPS |
| `slug` | `VARCHAR(150)` | NOT NULL, UNIQUE | Identifier URL-friendly (mis. `gampong-sidodadi`) |
| `nama` | `VARCHAR(150)` | NOT NULL | Nama gampong (mis. `Gampong Sidodadi`) |
| `kategori` | `VARCHAR(80)` | NULL | Tag karakteristik (mis. `Desa Pesisir`, `Desa Kota`) |
| `deskripsi` | `TEXT` | NULL | Ringkasan profil gampong |
| `center_lat` | `DECIMAL(10,7)` | NULL | Latitude titik pusat untuk fly-to peta |
| `center_lng` | `DECIMAL(10,7)` | NULL | Longitude titik pusat untuk fly-to peta |
| `boundary_geojson` | `LONGTEXT` | NULL | Objek GeoJSON geometry (`Polygon` / `MultiPolygon`) |
| `is_evacuation_hub` | `TINYINT(1)` | NOT NULL, DEFAULT `0` | `1` jika gampong ditetapkan sebagai titik kumpul evakuasi utama (mis. Gampong Sidodadi) |
| `status` | `VARCHAR(20)` | NOT NULL, DEFAULT `'active'` | `'active'` (terlihat semua user dengan `map:read`) atau `'draft'` (butuh `gampong:read_draft`) |
| `created_at` | `DATETIME` | NOT NULL | Waktu dibuat |
| `updated_at` | `DATETIME` | NOT NULL | Waktu diubah |

---

### 3.7 `gampong_media` (Galeri Foto Gampong)
Menyimpan daftar foto yang tampil pada kartu galeri profil gampong. File disimpan di private storage dan disajikan lewat endpoint terautentikasi.

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID media |
| `gampong_id` | `BIGINT UNSIGNED` | FK -> `gampong.id` ON DELETE CASCADE | Pemilik foto |
| `uploaded_by` | `BIGINT UNSIGNED` | FK -> `users.id` ON DELETE SET NULL, NULL | User pengunggah |
| `title` | `VARCHAR(150)` | NULL | Judul singkat foto |
| `caption` | `TEXT` | NULL | Keterangan foto |
| `file_path` | `VARCHAR(255)` | NOT NULL | Path relatif internal (mis. `gampong/12/uuid.jpg`) |
| `mime_type` | `VARCHAR(80)` | NOT NULL | MIME terdeteksi (mis. `image/jpeg`) |
| `is_cover` | `TINYINT(1)` | NOT NULL, DEFAULT `0` | Penanda foto sampul |
| `sort_order` | `INT` | NOT NULL, DEFAULT `0` | Urutan tampil |
| `created_at` | `DATETIME` | NOT NULL | Waktu upload |

---

### 3.8 `gampong_statistics` (Statistik Utama per Periode Tahun & Bulan)
Menyimpan data *Statistik Utama* pada panel kanan profil desa (luas, penduduk, KK, garis pantai, luas mangrove).

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID statistik |
| `gampong_id` | `BIGINT UNSIGNED` | FK -> `gampong.id` ON DELETE CASCADE | Relasi gampong |
| `tahun` | `SMALLINT UNSIGNED` | NOT NULL | Tahun data (mis. `2026`) |
| `bulan` | `TINYINT UNSIGNED` | NOT NULL, DEFAULT `0` | Bulan rekap (`0` = rekap tahunan, `1..12` = Januari–Desember) |
| `luas_wilayah_km2` | `DECIMAL(10,2)` | NULL | Luas wilayah (km²) |
| `jumlah_penduduk` | `INT UNSIGNED` | NULL | Jumlah penduduk (jiwa) |
| `kepala_keluarga` | `INT UNSIGNED` | NULL | Jumlah kepala keluarga (KK) |
| `garis_pantai_km` | `DECIMAL(8,2)` | NULL | Panjang garis pantai (km), opsional `0` untuk non-pesisir |
| `ekosistem_mangrove_ha` | `DECIMAL(10,2)` | NULL | Luas ekosistem mangrove (ha) |
| `sumber_data` | `VARCHAR(191)` | NULL | Sumber data (mis. `Survei Lapangan / BIG 2026`) |
| `updated_by` | `BIGINT UNSIGNED` | FK -> `users.id` ON DELETE SET NULL, NULL | User pengubah terakhir |
| `updated_at` | `DATETIME` | NOT NULL | Waktu pembaruan terakhir |

*Unique constraint:* `(gampong_id, tahun, bulan)`

---

### 3.9 `sdg_goals` (Master Tujuan SDGs Desa)

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID master SDG |
| `code` | `VARCHAR(20)` | NOT NULL, UNIQUE | Kode SDG (mis. `SDG-01`, `SDG-14`) |
| `title` | `VARCHAR(150)` | NOT NULL | Nama tujuan dalam Bahasa Indonesia |
| `icon_key` | `VARCHAR(60)` | NOT NULL | Key ikon untuk frontend |
| `color_hex` | `VARCHAR(7)` | NOT NULL | Warna badge (mis. `#E5243B`) |
| `sort_order` | `INT` | NOT NULL, DEFAULT `0` | Urutan tampil |

---

### 3.10 `gampong_sdg_scores` (Nilai SDGs per Gampong, Tahun & Bulan)

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID skor |
| `gampong_id` | `BIGINT UNSIGNED` | FK -> `gampong.id` ON DELETE CASCADE | Relasi gampong |
| `sdg_goal_id` | `BIGINT UNSIGNED` | FK -> `sdg_goals.id` ON DELETE RESTRICT | Relasi master SDG |
| `tahun` | `SMALLINT UNSIGNED` | NOT NULL | Tahun penilaian |
| `bulan` | `TINYINT UNSIGNED` | NOT NULL, DEFAULT `0` | Bulan rekap (`0` = tahunan, `1..12` = bulanan) |
| `score` | `DECIMAL(5,2)` | NOT NULL | Nilai skor (0.00 - 100.00) |
| `score_source` | `VARCHAR(20)` | NOT NULL, DEFAULT `'manual'` | `'calculated'` (dihitung dari parameter) atau `'manual'` (override admin) |
| `notes` | `TEXT` | NULL | Catatan tambahan untuk halaman detail SDGs |
| `updated_by` | `BIGINT UNSIGNED` | FK -> `users.id` ON DELETE SET NULL, NULL | User pengubah terakhir |
| `updated_at` | `DATETIME` | NOT NULL | Waktu pembaruan |

*Unique constraint:* `(gampong_id, sdg_goal_id, tahun, bulan)`

---

### 3.10.1 `gampong_sdg_parameters` (Parameter Manual SDGs per Bulan)
Menyimpan rincian parameter yang diinput manual oleh admin untuk setiap tujuan SDGs pada periode `(tahun, bulan)`. Jika `target_value > 0`, sistem dapat menghitung skor rata-rata pencapaian `(param_value / target_value) * 100` (dibatasi `0..100`) saat `score_source = 'calculated'`.

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID parameter |
| `gampong_id` | `BIGINT UNSIGNED` | FK -> `gampong.id` ON DELETE CASCADE | Relasi gampong |
| `sdg_goal_id` | `BIGINT UNSIGNED` | FK -> `sdg_goals.id` ON DELETE RESTRICT | Relasi tujuan SDG |
| `tahun` | `SMALLINT UNSIGNED` | NOT NULL | Tahun periode |
| `bulan` | `TINYINT UNSIGNED` | NOT NULL, DEFAULT `0` | Bulan periode (`0..12`) |
| `param_name` | `VARCHAR(150)` | NOT NULL | Nama parameter lapangan/manual |
| `param_value` | `DECIMAL(12,2)` | NOT NULL, DEFAULT `0.00` | Nilai aktual parameter |
| `target_value` | `DECIMAL(12,2)` | NULL | Nilai target opsional untuk hitung persentase otomatis |
| `unit` | `VARCHAR(40)` | NOT NULL, DEFAULT `''` | Satuan (mis. `%`, `KK`, `unit`, `ha`) |
| `notes` | `TEXT` | NULL | Catatan parameter |
| `sort_order` | `INT` | NOT NULL, DEFAULT `0` | Urutan tampil |
| `updated_by` | `BIGINT UNSIGNED` | FK -> `users.id` ON DELETE SET NULL, NULL | User pengubah terakhir |
| `updated_at` | `DATETIME` | NOT NULL | Waktu pembaruan |

---

### 3.11 `gampong_indicators` (Indikator Kunci)

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID indikator |
| `gampong_id` | `BIGINT UNSIGNED` | FK -> `gampong.id` ON DELETE CASCADE | Relasi gampong |
| `tahun` | `SMALLINT UNSIGNED` | NOT NULL | Tahun indikator |
| `bulan` | `TINYINT UNSIGNED` | NOT NULL, DEFAULT `0` | Bulan periode (`0..12`) |
| `code` | `VARCHAR(60)` | NOT NULL | Slug kunci (mis. `tutupan_mangrove`) |
| `label` | `VARCHAR(150)` | NOT NULL | Label tampilan (mis. `Tutupan Mangrove`) |
| `value_numeric` | `DECIMAL(6,2)` | NOT NULL | Nilai angka (mis. `72.00`) |
| `unit` | `VARCHAR(20)` | NOT NULL, DEFAULT `'%'` | Satuan nilai (`%`, `indeks`, `cm`, dll.) |
| `color_key` | `VARCHAR(30)` | NOT NULL, DEFAULT `'blue'` | Hint warna progress bar (`blue`, `green`, `amber`, `red`) |
| `sort_order` | `INT` | NOT NULL, DEFAULT `0` | Urutan tampil |
| `updated_by` | `BIGINT UNSIGNED` | FK -> `users.id` ON DELETE SET NULL, NULL | User pengubah terakhir |
| `updated_at` | `DATETIME` | NOT NULL | Waktu pembaruan |

*Unique constraint:* `(gampong_id, tahun, bulan, code)`

---

### 3.12 `evacuation_snapshots` (Snapshot Lokasi & Rute Evakuasi)
Menyimpan skenario dan snapshot lokasi evakuasi banjir ke titik aman (terutama **Gampong Sidodadi** sebagai titik kumpul), dengan atribut kelas level bahaya **AHC** yang disimpan fleksibel menunggu finalisasi parameter bersama dosen.

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID snapshot |
| `gampong_id` | `BIGINT UNSIGNED` | FK -> `gampong.id` ON DELETE SET NULL, NULL | Gampong asal lokasi (opsional) |
| `nama_lokasi` | `VARCHAR(180)` | NOT NULL | Nama lokasi/skenario snapshot (mis. `Dusun Kuala Sungai Pauh - Titik A`) |
| `asal_lat` | `DECIMAL(10,7)` | NOT NULL | Latitude titik asal lokasi |
| `asal_lng` | `DECIMAL(10,7)` | NOT NULL | Longitude titik asal lokasi |
| `tujuan_nama` | `VARCHAR(180)` | NOT NULL | Nama titik kumpul/aman tujuan (default: `Titik Kumpul Gampong Sidodadi`) |
| `tujuan_lat` | `DECIMAL(10,7)` | NOT NULL | Latitude titik aman tujuan |
| `tujuan_lng` | `DECIMAL(10,7)` | NOT NULL | Longitude titik aman tujuan |
| `ahc_hazard_level` | `VARCHAR(50)` | NOT NULL, DEFAULT `'belum_diklasifikasi'` | Kelas level bahaya AHC (`rendah`, `sedang`, `tinggi`, `sangat_tinggi`, `belum_diklasifikasi`) |
| `ahc_parameters_json` | `LONGTEXT` | NULL | JSON atribut/parameter AHC (kedalaman, jarak sungai, elevasi, skor klaster) |
| `route_geojson` | `LONGTEXT` | NULL | GeoJSON `LineString` / `MultiLineString` rute evakuasi (opsional) |
| `kedalaman_cm` | `DECIMAL(8,2)` | NULL | Identifikasi kedalaman genangan pada lokasi (cm) |
| `periode_bulan` | `VARCHAR(7)` | NULL | Periode bulan pemantauan (`YYYY-MM`) |
| `catatan` | `TEXT` | NULL | Catatan survei / instruksi evakuasi |
| `created_by` | `BIGINT UNSIGNED` | FK -> `users.id` ON DELETE SET NULL, NULL | Pembuat snapshot |
| `created_at` | `DATETIME` | NOT NULL | Waktu dibuat |
| `updated_at` | `DATETIME` | NOT NULL | Waktu diubah |

---

### 3.13 `infrastructure_plans` (Database Rencana Infrastruktur ke Depan)
Menyimpan rencana pembangunan infrastruktur dan tata ruang masa depan per gampong.

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID rencana |
| `gampong_id` | `BIGINT UNSIGNED` | FK -> `gampong.id` ON DELETE CASCADE | Gampong sasaran |
| `nama_rencana` | `VARCHAR(180)` | NOT NULL | Nama proyek / rencana infrastruktur |
| `kategori` | `VARCHAR(80)` | NOT NULL | Kategori (`Drainase & Banjir`, `Penahan Abrasi`, `Jalur & Titik Evakuasi`, `Air Bersih & Sanitasi`, `Tata Ruang & Permukiman`, `Lingkungan & SDA`) |
| `status_rencana` | `VARCHAR(40)` | NOT NULL, DEFAULT `'diusulkan'` | Status (`diusulkan`, `perencanaan`, `prioritas`, `berjalan`, `selesai`) |
| `tahun_target` | `SMALLINT UNSIGNED` | NULL | Estimasi tahun pelaksanaan |
| `bulan_target` | `TINYINT UNSIGNED` | NULL | Estimasi bulan target (`1..12`, opsional) |
| `estimasi_biaya` | `DECIMAL(16,2)` | NULL | Estimasi anggaran (IDR, opsional) |
| `latitude` | `DECIMAL(10,7)` | NULL | Latitude lokasi rencana (opsional untuk tampil di peta) |
| `longitude` | `DECIMAL(10,7)` | NULL | Longitude lokasi rencana (opsional) |
| `deskripsi` | `TEXT` | NULL | Uraian teknis & manfaat tata ruang |
| `created_by` | `BIGINT UNSIGNED` | FK -> `users.id` ON DELETE SET NULL, NULL | User pencatat |
| `created_at` | `DATETIME` | NOT NULL | Waktu dibuat |
| `updated_at` | `DATETIME` | NOT NULL | Waktu diubah |

---

### 3.14 `map_layer_categories` (Hierarki Kategori & Sub-Kategori Lapisan Peta)

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID kategori |
| `parent_id` | `BIGINT UNSIGNED` | FK -> `map_layer_categories.id` ON DELETE SET NULL, NULL | Kategori induk untuk susunan hierarki legenda (`0006`) |
| `slug` | `VARCHAR(80)` | NOT NULL, UNIQUE | Identifier kategori |
| `nama` | `VARCHAR(120)` | NOT NULL | Nama kategori / sub-kategori di sidebar |
| `icon_key` | `VARCHAR(60)` | NOT NULL, DEFAULT `'folder'` | Key ikon untuk header grup |
| `description` | `TEXT` | NULL | Deskripsi ringkas grup indikator |
| `sort_order` | `INT` | NOT NULL, DEFAULT `0` | Urutan tampil |

---

### 3.15 `map_layers` (Lapisan & Indikator Spasial Kustom)

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID layer |
| `category_id` | `BIGINT UNSIGNED` | FK -> `map_layer_categories.id` | Grup kategori / sub-kategori |
| `slug` | `VARCHAR(100)` | NOT NULL, UNIQUE | Identifier layer |
| `nama` | `VARCHAR(150)` | NOT NULL | Label checkbox layer |
| `geometry_type` | `VARCHAR(20)` | NOT NULL | Jenis geometri indikator (`polygon`, `line`, `point`, atau `mixed`) |
| `color_hex` | `VARCHAR(7)` | NOT NULL | Warna default layer di peta & legend |
| `icon_key` | `VARCHAR(60)` | NULL | Key ikon untuk pin/legend |
| `description` | `TEXT` | NULL | Deskripsi kegunaan indikator (`0006`) |
| `default_attributes_json` | `LONGTEXT` | NULL | Template JSON daftar kolom atribut kustom (`[{ "key", "label", "unit", "type" }]`) untuk form Studio Digitasi (`0006`) |
| `default_visible` | `TINYINT(1)` | NOT NULL, DEFAULT `0` | Aktif saat peta pertama dibuka |
| `sort_order` | `INT` | NOT NULL, DEFAULT `0` | Urutan di dalam kategori |
| `is_active` | `TINYINT(1)` | NOT NULL, DEFAULT `1` | Status aktif layer |

---

### 3.14 `map_features` (Data Geometri & POI per Layer)

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID fitur |
| `layer_id` | `BIGINT UNSIGNED` | FK -> `map_layers.id` ON DELETE CASCADE | Layer pemilik |
| `gampong_id` | `BIGINT UNSIGNED` | FK -> `gampong.id` ON DELETE SET NULL, NULL | Relasi gampong terkait (opsional) |
| `nama` | `VARCHAR(180)` | NOT NULL | Nama objek/titik (tampil di popup peta) |
| `deskripsi` | `TEXT` | NULL | Detail info pada popup |
| `geometry_type` | `VARCHAR(30)` | NOT NULL | `Point`, `Polygon`, `MultiPolygon`, `LineString` |
| `latitude` | `DECIMAL(10,7)` | NULL | Terisi jika fitur bertipe `Point` |
| `longitude` | `DECIMAL(10,7)` | NULL | Terisi jika fitur bertipe `Point` |
| `geojson_geometry` | `LONGTEXT` | NOT NULL | Objek GeoJSON geometry valid |
| `properties_json` | `LONGTEXT` | NULL | Atribut tambahan JSON (mis. parameter kualitas air pH/DO, tingkat risiko) |
| `recorded_at` | `DATE` | NULL | Tanggal pengukuran/pencatatan data |
| `created_by` | `BIGINT UNSIGNED` | FK -> `users.id` ON DELETE SET NULL, NULL | Pembuat data |
| `created_at` | `DATETIME` | NOT NULL | Waktu dibuat |
| `updated_at` | `DATETIME` | NOT NULL | Waktu diubah |

---

### 3.15 `import_logs` (Audit Import CSV/Excel/GeoJSON)

| Kolom | Tipe | Constraint | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | PK, AI | ID log |
| `user_id` | `BIGINT UNSIGNED` | FK -> `users.id` | Pengunggah |
| `import_type` | `VARCHAR(50)` | NOT NULL | `statistics`, `sdgs`, `indicators`, `geojson` |
| `filename` | `VARCHAR(255)` | NOT NULL | Nama file asli |
| `total_rows` | `INT UNSIGNED` | NOT NULL, DEFAULT `0` | Total baris diproses |
| `success_rows` | `INT UNSIGNED` | NOT NULL, DEFAULT `0` | Baris berhasil |
| `failed_rows` | `INT UNSIGNED` | NOT NULL, DEFAULT `0` | Baris gagal |
| `error_summary_json` | `LONGTEXT` | NULL | Daftar nomor baris & pesan error JSON |
| `created_at` | `DATETIME` | NOT NULL | Waktu eksekusi import |

---

## 4. Indeks yang Disarankan

- `users`: index pada `(role_id, is_active)`.
- `refresh_tokens`: index pada `(user_id, expires_at)` dan `(session_id)`.
- `revoked_access_tokens`: index pada `(expires_at)`.
- `gampong`: index pada `(kecamatan_id, status)` dan index pada `nama`.
- `gampong_statistics`, `gampong_sdg_scores`, `gampong_indicators`: index pada `(tahun)` selain unique index `(gampong_id, ...)`.
- `map_features`: index pada `(layer_id)` dan `(gampong_id)`.

## 5. Seed Data Awal & Pelacakan Migrasi

Saat startup (`AUTO_MIGRATE=true`), `database.RunMigrations` membuat tabel internal `schema_migrations (version, applied_at)` untuk mencatat file `*.up.sql` yang sudah diterapkan. File `0002_seed.down.sql` disusun dalam urutan *reverse foreign key* agar perintah `go run ./cmd/api --reset-db` (non-production) dapat melakukan reset bersih tanpa error constraint FK.

Data seed awal (`0002_seed.up.sql`, `0005_target_5_gampong_seed.up.sql`, `0007_seed_hierarchical_indicators.up.sql`, & `0008_seed_government_roles.up.sql`):
1. Master `permissions` (11 izin sesuai daftar di `docs/backend/contract.md`, termasuk `evacuation:write` & `infrastructure:write`).
2. Role awal `roles` beserta mapping `role_permissions` (`0002` + `0008`):
   - `admin` (*Super Admin*, `is_system=1`), `staff-pemerintah` (*Staf Pemerintah Kota*), `petugas` (*Petugas Lapangan*), `perangkat-gampong` (*Perangkat Gampong*), `operator` (*Operator Data*), dan `viewer` (*Viewer*).
3. 1 akun `admin` awal pada `users` dibuat otomatis oleh `EnsureBootstrapAdmin` dari env `BOOTSTRAP_ADMIN_*` jika tabel `users` masih kosong; bila `SEED_ROLE_ACCOUNTS=true`, `EnsureBootstrapRoleAccounts` ikut menambahkan secara idempoten 4 akun peran awal (`staf.pemko@langsakota.go.id`, `petugas@langsakota.go.id`, `gampong@langsakota.go.id`, `peninjau@langsakota.go.id`) menggunakan `BOOTSTRAP_STAFF_PASSWORD` tanpa menimpa akun eksisting.
4. Daftar `kecamatan` di Kota Langsa (5 kecamatan dengan kode Kemendagri `117401`–`117405`).
5. Master `sdg_goals` (6 tujuan SDGs Desa dalam Bahasa Indonesia).
6. Hierarki kategori (`parent_id`), 4 sub-kategori (`hidrometeorologi-pesisir`, `ekosistem-pesisir-mangrove`, `jaringan-akses-drainase`, `fasilitas-layanan-publik`), serta indikator kustom lengkap (`default_attributes_json`, `polygon`/`point`/`line`) pada `0007_seed_hierarchical_indicators.up.sql`:
   - `lahan-hijau-pertanian` (`polygon`), `jalur-drainase-primer` (`line`), `koridor-jalan-evakuasi` (`line`), `fasilitas-kesehatan-pendidikan` (`point`), beserta 5 fitur sampel Kota Langsa (`map_features`).
7. Tepat **5 gampong sasaran PKM** yang diekstrak koordinat Geuchik & konteks wilayahnya dari shapefile BIG `data/maps/KAB_LANGSA`:
   - `Gampong Sidodadi` (`is_evacuation_hub = 1` — **Titik Kumpul Evakuasi**)
   - `Gampong Sidorejo`
   - `Gampong Pondok Pabrik`
   - `Gampong Pondok Keumuning`
   - `Gampong Sungai Pauh` *(area fokus perumahan dekat Kuala Langsa / Matang Seulimeng)*
8. Data awal statistik bulanan/tahunan, skor + parameter manual SDGs per bulan, indikator kunci, fitur peta dari shapefile BIG (`batas-kecamatan-big`, `permukiman-big`, `jaringan-jalan-big`, `sungai-alur-big`, `garis-pantai-big`) & titik pantau kedalaman, snapshot evakuasi contoh, serta daftar rencana infrastruktur ke depan.
