# Panduan UI, Styling & Konvensi Frontend (`apps/frontend`)

Dokumen ini menjadi acuan desain antarmuka untuk aplikasi **Infografis & Sistem Informasi Geospasial 5 Gampong Kota Langsa** (Vue 3 + TypeScript + Pinia + Tailwind CSS + Leaflet), mengacu pada [referensi.jpeg](file:///d:/Project/1job/infografis-gampong-kota-langsa/docs/referensi.jpeg) serta prototype awal di [apps/frontend-old](file:///d:/Project/1job/infografis-gampong-kota-langsa/apps/frontend-old). Rincian pembaruan desain terbaru terdokumentasi di [perubahan-styling.md](perubahan-styling.md).

---

## 1. Prinsip Bahasa & Tata Letak Utama

- **100% Bahasa Indonesia:** Seluruh teks antarmuka, tombol, label formulir, tooltip, nama tujuan SDGs, indikator, kategori lapisan, notifikasi, dan pesan validasi menggunakan Bahasa Indonesia baku yang ringkas.
- **Model Akses (Public Viewer + Login Institusional + Dashboard Petugas `/admin/*`):**
  - Rute `/public` (dan `/` bagi pengunjung yang belum login) menampilkan **Halaman Public Viewer** secara *read-only* tanpa perlu login — menampilkan peta interaktif, legenda hierarki, 5 gampong aktif Kota Langsa, profil, SDGs, statistik, indikator, modal infografis, snapshot evakuasi, dan rencana infrastruktur tanpa tombol tulis/edit/hapus.
  - Halaman **Masuk Portal Petugas** (`/login`) menggunakan layout 2-kolom dengan panel kiri hero instansi (`#0B1F3A`, garis topografi `.gov-topo-bg`, aksen `#C89B3C`) dan kartu autentikasi di kanan plus tautan ke `/public`.
  - Tombol **Masuk Petugas** / **Dashboard Petugas (`/admin/*`)** membuka sidebar Civic Navy terstruktur (`Utama`, `Geospasial & Indikator`, `Data Gampong & Program`, `Tata Kelola Akses` termasuk **Pengaturan Akun** `/admin/akun` untuk ubah nama, email, kata sandi, dan keluar semua perangkat) sesuai array `permissions` akun.
- **Tata Letak Viewer Peta (`100vh` Desktop Grid di atas `#F4F7FA`):**
  1. **Header Atas (`60px`):** Permukaan Civic Navy `#0B1F3A` dengan strip aksen emas `#C89B3C`, lencana PKM/Pemko Langsa, dropdown pemilih **5 Gampong Sasaran** & **Tahun/Bulan**, pencarian cepat terpusat (`GlobalSearchBox` ber-debounce `500ms` dengan dropdown rekomendasi/perkiraan *fuzzy* lintas gampong, indikator, & objek peta), tombol toolbar instansi (**Snapshot Evakuasi**, **Rencana Infrastruktur**), tombol utama **Dashboard Petugas (`/admin`)**, dan chip akun/mode.
  2. **Sidebar Kiri (`304px`):** **Legenda & Lapisan Peta Hierarkis** dengan kontrol massal **Tampilkan / Sembunyikan Semua**, tombol **Ciutkan / Bentangkan Semua**, rasio counter aktif (`N/Total Aktif`), serta `LayerTreeBranch` berkategori rapi (checkbox induk-anak, baris indikator 2 baris tanpa kepotong, tombol cepat **Fokus 1 Lapisan**, badge jumlah fitur, kartu pintasan **Studio Digitasi Peta →**, slider transparansi `10%–100%`, dan pemilih Basemap).
  3. **Kanvas Tengah (`flex-1`):** Peta interaktif Leaflet 2D Kota Langsa dengan *floating status pill* wilayah aktif di kiri atas, tooltip peta modern berborder `#DCE4EE`, toggle **Mode 3D Perspektif**, batas resmi 5 gampong 2026, penanda **Titik Kumpul Sidodadi**, dan rendering poligon/garis/pinpoint dinamis.
  4. **Sidebar Kanan (`372px`):** **Profil Wilayah Gampong** dengan kartu identitas beraksen navy, galeri dokumentasi terautentikasi (`/api/v1/media/{id}/file`), kartu ringkasan **SDGs Desa** (berdasarkan periode bulan-tahun terpilih + tombol detail parameter), **Statistik Utama** (`tabular-nums`), **Indikator Kunci**, serta ringkasan **Evakuasi & Rencana Ke Depan**.
  5. **Footer Bawah (`32px`, `hidden lg:flex`):** Permukaan `#08172B` dengan sumber data (`BIG RBI 50K, KLHK, BMKG, Pemko Langsa, Survei Lapangan 2026`), koordinat kursor `.font-mono-tabular`, level zoom, dan indikator koneksi API.
- **Tata Letak Mobile (`< lg`, `< 1024px`) — Bottom Navigation + Bottom Sheet Drawer:**
  - **Viewer Peta (`DashboardView.vue`):** Peta (`MapCanvas`) tampil penuh di atas bilah navigasi bawah 5 tab tetap (**Peta | Lapisan | Profil | Evakuasi | Lainnya**) sehingga peta tidak tergeser ke bawah. Tab **Lapisan**, **Profil**, dan **Lainnya ("Menu Aplikasi")** membuka komponen `MobileBottomSheet.vue` (*slide-up rounded drawer* dengan *drag handle*, filter bulan/tahun/pencarian gampong, serta pintasan Layanan & Akses Petugas). `LayerPanel` & `ProfilePanel` menerima prop opsional `embedded` agar tampil penuh tanpa double-scroll di dalam sheet.
  - **Dashboard Petugas (`AdminLayout.vue`):** Sidebar gelap digantikan pada layar kecil oleh bilah navigasi bawah 5 tab (4 menu teratas sesuai RBAC + **Lainnya**) dan drawer **Menu Aplikasi** berisi seluruh modul berikon lembut berkategori plus **Lihat Peta Live** & **Keluar**, dengan `pb-24 lg:pb-0` pada `<main>`.
  - **Kelas Utilitas Mobile (`src/assets/main.css`):** `.safe-area-bottom` untuk notch/home bar perangkat mobile dan `.no-scrollbar` untuk bar gulir horizontal (termasuk toolbar lompat gampong di `SpatialDrawMap.vue`).

---

## 2. Token Warna, Tipografi & Kelas Utilitas GovTech (`src/assets/main.css`)

- **Tipografi:** `Plus Jakarta Sans` (`400`–`800`) untuk UI + `JetBrains Mono` (`400`–`600`, `.font-mono-tabular`) untuk koordinat, kode wilayah, tanggal, dan angka statistik sejajar (`.tabular-nums`).
- **Kelas Utilitas Bersama (`@layer components`):** `.gov-card`, `.gov-label`, `.gov-input`, `.gov-select`, `.gov-textarea`, `.gov-btn-primary`, `.gov-btn-navy`, `.gov-btn-secondary`, `.gov-btn-danger`, `.gov-table`, dan `.gov-topo-bg` dibungkus di `@layer components` agar tidak mengalahkan `@layer utilities` Tailwind v4.
- **Aturan Kontainer Leaflet:** Jangan memberi `height: 100%` / `width: 100%` unlayered pada `.leaflet-container`; komponen peta wajib memakai wrapper bertinggi eksplisit (`min-h-[360px]` + `heightClass` / `min-h-[420px]`), `.map-wrapper-isolate`, dan `ResizeObserver` (`invalidateSize()`).

| Token / Elemen | Warna | Keterangan |
| :--- | :--- | :--- |
| **Civic Navy (`--gov-navy-900` / `950`)** | `#0B1F3A` / `#08172B` | Header utama, footer, sidebar admin, header 4 modal viewer, & tombol instansi (`#132C4E`) |
| **Civic Gold (`--gov-gold`)** | `#C89B3C` | Garis aksen resmi di header, sidebar, & batas atas komponen hero |
| **Institutional Blue (`--gov-blue`)** | `#0E5A8A` (hover `#0A4770`) | Tombol aksi utama, link aktif, focus ring, & badge aktif |
| **Canvas Background (`--gov-bg`)** | `#F4F7FA` | Latar dashboard admin, area konten modal, & kanvas halaman |
| **Border & Hairline (`--gov-border`)** | `#DCE4EE` | Garis tepi `.gov-card`, `.gov-table`, sidebar viewer, & tooltip peta |
| **Risiko Abrasi / Bahaya Sangat Tinggi** | `#dc2626` (`red-600`) | Kotak abrasi & marker bahaya tinggi/sangat tinggi |
| **Risiko Banjir / Sedang** | `#f59e0b` (`amber-500`) | Genangan/kedalaman sedang |
| **Lingkungan & SDA / Mangrove** | `#16a34a` (`green-600`) | Vegetasi, mangrove, kualitas air baik |
| **Titik Kumpul Evakuasi (Sidodadi)** | `#0d9488` (`teal-600`) | Penanda aman & tujuan evakuasi |
| **Infrastruktur & Rencana ke Depan** | `#ea580c` (`orange-600`) | Infrastruktur eksisting & titik usulan rencana |

---

## 3. Interaksi Khusus yang Wajib Tersedia

1. **Modal Detail Infografis Fitur Peta:** Menampilkan foto terautentikasi, koordinat/panjang/estimasi luas geometri, tanggal pantau, atribut khusus indikator (`default_attributes` / `attributes`), grid parameter lapangan, deskripsi temuan, dan rekomendasi mitigasi.
2. **Studio Digitasi Peta Kota Langsa (`/admin/peta-input`, komponen `SpatialDrawMap`):** Menggantikan *drag rectangle* satu tombol menjadi studio digitasi penuh dengan latar batas 5 gampong Kota Langsa & tombol lompat gampong cepat, mode **Layar Penuh (`F`/`Esc`)**, riwayat **Undo/Redo (`Ctrl+Z`/`Ctrl+Y`)**, titik bantu tengah `+` (tahan & geser untuk menambah belokan garis/poligon secara *real-time*), hapus titik sudut via klik kanan, toggle **Tambah Titik / Geser & Edit (`M`)**, pintasan keyboard (`?`), mendukung **Poligon** (estimasi luas m²/ha), **Pinpoint**, dan **Garis** (panjang m/km), plus form atribut kustom & import GeoJSON.
3. **Halaman Terpisah Dashboard Petugas (`/admin/*`):** Pemisahan tugas di `AdminIndicatorsView`, `AdminSpatialInputView`, `AdminGampongView`, `AdminSdgsView`, `AdminEvacuationView`, `AdminInfrastructureView`, dan `AdminUsersRbacView` sesuai permission RBAC.
