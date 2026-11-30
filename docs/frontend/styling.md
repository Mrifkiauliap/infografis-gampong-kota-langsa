# Panduan UI, Styling & Konvensi Frontend (`apps/frontend`)

Dokumen ini menjadi acuan desain antarmuka untuk aplikasi **Infografis & Sistem Informasi Geospasial 5 Gampong Kota Langsa** (Vue 3 + TypeScript + Pinia + Tailwind CSS + Leaflet), mengacu pada [referensi.jpeg](file:///d:/Project/1job/infografis-gampong-kota-langsa/docs/referensi.jpeg) serta prototype awal di [apps/frontend-old](file:///d:/Project/1job/infografis-gampong-kota-langsa/apps/frontend-old).

---

## 1. Prinsip Bahasa & Tata Letak Utama

- **100% Bahasa Indonesia:** Seluruh teks antarmuka, tombol, label formulir, tooltip, nama tujuan SDGs, indikator, kategori lapisan, notifikasi, dan pesan validasi menggunakan Bahasa Indonesia baku yang ringkas.
- **Model Akses (Public Viewer + Login Admin/Operator):**
  - Rute `/public` (dan `/` bagi pengunjung yang belum login) menampilkan **Halaman Public Viewer** secara *read-only* tanpa perlu login — menampilkan peta interaktif, 5 gampong aktif, profil, SDGs, statistik, indikator, modal infografis, snapshot evakuasi, dan rencana infrastruktur tanpa tombol tulis/edit/hapus/gambar kotak abrasi.
  - Tombol **Masuk Admin** (`/login`) membuka akses penuh pengelolaan data (`Kelola Data`, `Gambar Kotak Abrasi`, `Simpan Snapshot Lokasi`, `Tambah Rencana Infrastruktur`, serta manajemen user & RBAC) sesuai array `permissions` akun.
- **Tata Letak Dasbor 3-Kolom (`100vh` Desktop Grid):**
  1. **Header Atas (`56px`):** Brand PKM/FST Unsam, dropdown pemilih **5 Gampong Sasaran** (`Sidodadi — Titik Kumpul`, `Sidorejo`, `Pondok Pabrik`, `Pondok Keumuning`, `Sungai Pauh`), pemilih periode **Tahun & Bulan**, pencarian cepat lokasi/fitur, badge peran aktif, tombol panel **Snapshot Evakuasi**, **Rencana Infrastruktur**, **Kelola Data (Admin)**, dan **Keluar**.
  2. **Sidebar Kiri (`288px`–`312px`):** **Lapisan Peta** dikelompokkan sesuai domain riset (Batas Wilayah BIG, Kebencanaan & Abrasi/Kedalaman, Lingkungan & SDA, Infrastruktur & Tata Ruang, Titik Kumpul & Evakuasi, Lapisan Referensi BIG), slider transparansi overlay (`10%–100%`), dan pemilih Basemap (`Google Hybrid`, `Google Satellite`, `Esri Imagery`, `OpenStreetMap`, `OpenTopoMap`).
  3. **Kanvas Tengah (`flex-1`):** Peta interaktif Leaflet 2D dengan toggle **Mode 3D Perspektif** (CSS `perspective` + `rotateX`), kontrol zoom, reset posisi ke pusat Kota Langsa/gampong aktif, penanda khusus **Titik Kumpul Sidodadi**, alat **Kotak Abrasi (Drag Rectangle)** khusus user dengan permission `features:write`, dan penanda titik infografis dengan indikator **kedalaman (cm)**.
  4. **Sidebar Kanan (`340px`–`368px`):** **Profil Gampong** aktif meliputi identitas & status titik kumpul, galeri dokumentasi terautentikasi (`/api/v1/media/{id}/file`), kartu ringkasan **SDGs Desa** (berdasarkan periode bulan-tahun terpilih + tombol detail parameter), **Statistik Utama** 5 kartu metrik, dan **Indikator Kunci** progress bar.
  5. **Footer Bawah (`28px`):** Sumber data (`BIG, KLHK, BMKG, Pemko Langsa, Survei Lapangan 2026`), koordinat kursor real-time (`Lat, Lng`), level zoom, dan indikator koneksi API.

---

## 2. Token Warna & Komponen

| Token / Elemen | Warna | Keterangan |
| :--- | :--- | :--- |
| **Header & Footer Surface** | `#0f172a` (`slate-900`) | Teks terang `slate-100` / `slate-400`, border `slate-800` |
| **Aksen Utama** | `#0284c7` (`sky-600`) / `#0369a1` (`sky-700`) | Tombol utama, focus ring, highlight gampong aktif |
| **Panel & Kartu** | `#ffffff` di atas `#f8fafc` (`slate-50`) | Border tipis `#e2e8f0` (`slate-200`), radius `rounded-xl` / `rounded-2xl` |
| **Risiko Abrasi / Bahaya Sangat Tinggi** | `#dc2626` (`red-600`) | Kotak abrasi & marker bahaya tinggi/sangat tinggi |
| **Risiko Banjir / Sedang** | `#f59e0b` (`amber-500`) | Genangan/kedalaman sedang |
| **Lingkungan & SDA / Mangrove** | `#16a34a` (`green-600`) | Vegetasi, mangrove, kualitas air baik |
| **Titik Kumpul Evakuasi (Sidodadi)** | `#0d9488` (`teal-600`) | Penanda aman & tujuan evakuasi |
| **Infrastruktur & Rencana ke Depan** | `#ea580c` (`orange-600`) | Infrastruktur eksisting & titik usulan rencana |

---

## 3. Interaksi Khusus yang Wajib Tersedia

1. **Modal Detail Infografis Titik Peta:** Menampilkan foto terautentikasi, koordinat, tanggal pantau, nilai **Identifikasi Kedalaman (`cm`)** + **Level Bahaya**, grid parameter lapangan, deskripsi temuan, dan rekomendasi mitigasi.
2. **Alat Gambar Kotak Abrasi (`Drag Box`):** Saat mode *Gambar Kotak Abrasi* diaktifkan oleh admin/operator (`features:write`), drag mouse di peta menghasilkan bounding box persegi panjang berwarna merah (`Polygon` GeoJSON) lalu membuka form singkat nama lokasi, tingkat abrasi, periode bulan, dan deskripsi untuk disimpan ke database.
3. **Panel Rekap Bulanan & Form Parameter Manual SDGs:** Memungkinkan pemilihan periode `(Tahun, Bulan)` dan input baris parameter manual (`Nama Parameter`, `Nilai Aktual`, `Target`, `Satuan`, `Catatan`) per tujuan SDGs dengan pilihan hitung skor otomatis atau override manual.
4. **Panel Snapshot Lokasi Evakuasi & Rencana Infrastruktur:** Drawer/modal terdedikasi untuk menyimpan snapshot titik asal -> titik kumpul (`Sidodadi`), level bahaya AHC (opsional/fleksibel), kedalaman genangan, serta mengelola daftar rencana infrastruktur masa depan per gampong.
5. **Panel Administrasi User & RBAC:** Mengelola peran dinamis + checklist hak akses serta akun pengguna sesuai permission `roles:manage` dan `users:manage`.
