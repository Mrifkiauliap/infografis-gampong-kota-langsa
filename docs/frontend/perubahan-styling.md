# Catatan Perubahan Styling & Perbaikan Peta (`apps/frontend`)

Dokumen ini merangkum perubahan desain antarmuka menuju standar **Government-Ready / GovTech GIS** serta perbaikan teknis rendering peta Leaflet pada Tailwind CSS v4.

---

## 1. Tujuan & Arah Desain
- Menghadirkan antarmuka yang bersih, formal, berwibawa, dan konsisten di seluruh halaman (Login, Public Viewer, Modal Informasi, serta Dashboard Petugas `/admin/*`).
- Memastikan seluruh peta interaktif (`MapCanvas.vue` dan `SpatialDrawMap.vue`) selalu merender penuh tanpa *height collapse* maupun artefak GPU *tile*.

---

## 2. Token Warna & Tipografi Utama

| Token / Elemen | Nilai / Kelas | Kegunaan |
| :--- | :--- | :--- |
| **Civic Navy** | `#0B1F3A` (`--gov-navy-900`) / `#08172B` (`--gov-navy-950`) | Header aplikasi, footer status bar, sidebar admin, header 4 modal viewer, tombol aksi instansi (`#132C4E`) |
| **Civic Gold** | `#C89B3C` (`--gov-gold`) | Strip aksen resmi di header, sidebar, & batas atas hero login |
| **Institutional Blue** | `#0E5A8A` (`--gov-blue`, hover `#0A4770`) | Tombol aksi utama, item aktif, focus ring, highlight kontrol |
| **Cool Slate Canvas** | `#F4F7FA` (`--gov-bg`) | Latar dashboard admin, area isi modal, & halaman publik |
| **Hairline Border** | `#DCE4EE` (`--gov-border`) | Border kartu, tabel, panel kiri/kanan, & tooltip peta |
| **Font UI & Angka** | `Plus Jakarta Sans` + `JetBrains Mono` (`.font-mono-tabular`, `.tabular-nums`) | Keterbacaan label tinggi + angka koordinat, skor, dan tanggal sejajar |

---

## 3. Utilitas `@layer components` & Aturan Tailwind CSS v4

Seluruh kelas `.gov-*` pada [apps/frontend/src/assets/main.css](../../apps/frontend/src/assets/main.css) dibungkus di dalam `@layer components { ... }` agar **tidak mengalahkan** `@layer utilities` milik Tailwind v4 (`pl-9`, `px-2.5`, `w-auto`, `h-[490px]`, dsb.):

- **Kartu & Tabel:** `.gov-card`, `.gov-table`
- **Form:** `.gov-label`, `.gov-input`, `.gov-select`, `.gov-textarea`
- **Tombol:** `.gov-btn-primary`, `.gov-btn-navy`, `.gov-btn-secondary`, `.gov-btn-danger`
- **Hero Pattern:** `.gov-topo-bg`

---

## 4. Ringkasan Perubahan Per Area

1. **Halaman Login ([LoginView.vue](../../apps/frontend/src/views/LoginView.vue)):**
   - Diubah menjadi layout 2-kolom (`lg:grid-cols-12`): kolom kiri hero Civic Navy berlatar pola topografi + lencana Pemko Langsa · PKM FST Unsam + 3 ringkasan kapabilitas, dan kolom kanan kartu login instansi beserta tombol Portal Publik `/public`.
2. **Viewer Peta Utama ([DashboardView.vue](../../apps/frontend/src/views/DashboardView.vue), [AppHeader.vue](../../apps/frontend/src/components/AppHeader.vue), [AppFooter.vue](../../apps/frontend/src/components/AppFooter.vue), [LayerPanel.vue](../../apps/frontend/src/components/LayerPanel.vue), [LayerTreeBranch.vue](../../apps/frontend/src/components/LayerTreeBranch.vue), [MapCanvas.vue](../../apps/frontend/src/components/MapCanvas.vue), [ProfilePanel.vue](../../apps/frontend/src/components/ProfilePanel.vue)):**
   - Header (`60px`) dan footer (`32px`) beraksen `#C89B3C` dengan tombol toolbar tenang.
   - Panel legenda hierarki rapi, kartu pintasan Studio Digitasi beraksen biru instansi, kontrol kanan atas peta berbaris rata kanan (`items-end` + tombol `36x36px`), dan *floating status pill* wilayah aktif di kiri atas peta.
3. **4 Modal Viewer ([InfographicModal.vue](../../apps/frontend/src/components/InfographicModal.vue), [SdgsDetailModal.vue](../../apps/frontend/src/components/SdgsDetailModal.vue), [EvacuationModal.vue](../../apps/frontend/src/components/EvacuationModal.vue), [InfrastructureModal.vue](../../apps/frontend/src/components/InfrastructureModal.vue)):**
   - Seluruh header modal diseragamkan memakai Civic Navy + garis `#C89B3C`, kartu `.gov-card`, form `.gov-*`, dan angka `.tabular-nums`.
4. **Dashboard Petugas `/admin/*` ([AdminLayout.vue](../../apps/frontend/src/views/admin/AdminLayout.vue) + 8 views admin):**
   - Sidebar Civic Navy berseksi (*Utama*, *Geospasial & Indikator*, *Data Gampong & Program*, *Tata Kelola Akses*), breadcrumb header, dan penyeragaman seluruh form/tabel memakai `.gov-*`.

---

## 5. Perbaikan Bug Peta Kosong (`0px` Collapse) & Tile 2D

1. **Cascade `.leaflet-container`:** Menghapus `width: 100%; height: 100%;` unlayered pada `.leaflet-container` di [main.css](../../apps/frontend/src/assets/main.css) karena aturan unlayered di Tailwind v4 menimpa kelas utilitas tinggi eksplisit (`h-[490px]`, `h-[400px]`, `h-[420px]`) dan menyebabkan kontainer peta menyusut ke `0px`.
2. **Pembatasan `preserve-3d`:** Mengubah `.leaflet-pane, .leaflet-tile-pane, .leaflet-layer, .leaflet-tile-container` agar `transform-style: preserve-3d` hanya aktif di dalam `.map-3d-canvas.is-3d` sehingga peta 2D (`SpatialDrawMap.vue` maupun `MapCanvas.vue` mode 2D) aman dari *tile rendering blank*.
3. **Wrapper Eksplisit & `ResizeObserver`:** [SpatialDrawMap.vue](../../apps/frontend/src/components/SpatialDrawMap.vue) memakai wrapper eksplisit (`relative w-full min-h-[360px]`) dengan `.map-wrapper-isolate` untuk kanvas Leaflet dan memanggil `map.invalidateSize()` via `ResizeObserver` + `requestAnimationFrame` (juga diterapkan pada [MapCanvas.vue](../../apps/frontend/src/components/MapCanvas.vue) dengan `min-h-[420px]`).
4. **Mode Layar Penuh, Undo/Redo & Pintasan Keyboard Digitasi ([SpatialDrawMap.vue](../../apps/frontend/src/components/SpatialDrawMap.vue)):**
   - **Layar Penuh (`F` / `Esc`):** Tombol *Layar Penuh (F)* memperluas peta digitasi secara penuh (`fixed inset-0 z-[60]`) dengan `invalidateSize()` otomatis agar penandaan poligon, pinpoint, dan garis di Kota Langsa lebih presisi.
   - **Riwayat Undo / Redo (`Ctrl+Z` / `Ctrl+Y` / `Ctrl+Shift+Z`):** Mencatat riwayat hingga 50 langkah termasuk tambah titik, seret titik, sisip/geser titik tengah (`+`), hapus titik via klik kanan, maupun bersihkan gambar (`Hapus Gambar`), serta otomatis aman saat fokus berada di dalam input/textarea form.
   - **Edit Geometri Halus & Titik Bantu Tengah (`+`):** Setiap segmen garis/poligon menampilkan titik bantu tengah (`+`) yang bisa langsung ditahan-geser atau diklik untuk menambah belokan baru, lengkap dengan pelenturan bentuk *real-time* saat drag, *rubber-band preview* kursor, dan toggle **Tambah Titik / Geser & Edit (`M`)** agar klik peta tidak menambah titik baru saat merapikan bentuk.
   - **Pintasan Tambahan & Panel Panduan (`?`):** `Backspace` (undo titik terakhir), `C` (fokus kamera ke gambar), `R` (reset Kota Langsa), `M` (ganti mode Tambah Titik / Geser & Edit), dan `+`/`-` (zoom in/out).

---

## 6. Dukungan Antarmuka Mobile & Bottom Sheet Drawer (`< lg`)

1. **Komponen `MobileBottomSheet.vue` ([MobileBottomSheet.vue](../../apps/frontend/src/components/MobileBottomSheet.vue)):** Drawer naik berujung membulat (`rounded-t-3xl`) khusus mobile (`lg:hidden`) lengkap dengan *drag handle pill*, judul & subjudul konteks akun/periode, tombol tutup (`X`), penguncian scroll latar belakang aman, penutupan via `Escape`/backdrop, serta padding `.safe-area-bottom`.
2. **Viewer Peta Mobile ([DashboardView.vue](../../apps/frontend/src/views/DashboardView.vue), [AppHeader.vue](../../apps/frontend/src/components/AppHeader.vue), [AppFooter.vue](../../apps/frontend/src/components/AppFooter.vue), [LayerPanel.vue](../../apps/frontend/src/components/LayerPanel.vue), [ProfilePanel.vue](../../apps/frontend/src/components/ProfilePanel.vue)):**
   - Pada viewport `< lg`, `MapCanvas` tetap mengisi penuh layar di atas **Bottom Navigation Bar 5 Tab** (*Peta | Lapisan | Profil | Evakuasi | Lainnya*), dengan sidebar desktop & footer desktop disembunyikan (`hidden lg:flex`).
   - Tab **Lapisan** dan **Profil** membuka masing-masing panel dalam mode `:embedded="true"` di dalam `MobileBottomSheet`, sedangkan **Lainnya** membuka sheet **Menu Aplikasi** berisi filter Bulan/Tahun, pencarian gampong, **Snapshot Evakuasi**, **Rencana Infrastruktur**, **Matriks SDGs Desa**, serta pintasan akun/petugas.
3. **Dashboard Petugas Mobile ([AdminLayout.vue](../../apps/frontend/src/views/admin/AdminLayout.vue)) & Form Responsif:**
   - Mengganti sidebar slide-over di mobile dengan bilah navigasi bawah 5 tab (4 rute cepat teratas sesuai RBAC + **Lainnya**) dan drawer **Menu Aplikasi** bergaya kartu ikon lembut berkategori (*Utama*, *Geospasial & Indikator*, *Data Gampong & Program*, *Tata Kelola Akses*, serta *Tindakan & Navigasi*).
   - Strip lompat gampong pada [SpatialDrawMap.vue](../../apps/frontend/src/components/SpatialDrawMap.vue) diposisikan tepat di atas area peta sebagai 1 baris gulir horizontal (`whitespace-nowrap shrink-0 .no-scrollbar`) sehingga tidak lagi menutupi kanvas peta di ponsel, disertai baris kontrol peta ringkas 1 baris; bar indikator [AdminSpatialInputView.vue](../../apps/frontend/src/views/admin/AdminSpatialInputView.vue), filter [AdminGampongView.vue](../../apps/frontend/src/views/admin/AdminGampongView.vue), [AdminSdgsView.vue](../../apps/frontend/src/views/admin/AdminSdgsView.vue), dan input dinamis (`grid-cols-2 sm:grid-cols-12`) disusun responsif agar bebas *overlap* pada layar `~414px`.
4. **Kontrol Massal & UX Tree Checkbox Lapisan ([dashboard.ts](../../apps/frontend/src/stores/dashboard.ts), [LayerPanel.vue](../../apps/frontend/src/components/LayerPanel.vue), [LayerTreeBranch.vue](../../apps/frontend/src/components/LayerTreeBranch.vue)):**
   - Menambahkan tombol **Tampilkan** (munculkan semua indikator sekaligus) dan **Sembunyikan** (matikan semua lapisan sekaligus) plus tombol **Ciutkan / Bentangkan Semua** grup kategori tepat di bawah kolom pencarian.
   - Kategori tingkat atas dibungkus kartu terstruktur dengan badge rasio aktif biru, checkbox lebih besar (`h-4 w-4`), baris indikator 2-baris agar nama panjang terbaca utuh beserta sub-label ikon geometri, tombol **Fokus 1 Lapisan** (`Focus`) untuk menyembunyikan lapisan lain dengan 1 klik, serta debounce `500ms` pada pencarian indikator.
5. **Pencarian Global Ber-Debounce & Rekomendasi Fuzzy ([GlobalSearchBox.vue](../../apps/frontend/src/components/GlobalSearchBox.vue), [search.ts](../../apps/frontend/src/utils/search.ts), [AppHeader.vue](../../apps/frontend/src/components/AppHeader.vue), [DashboardView.vue](../../apps/frontend/src/views/DashboardView.vue)):**
   - Memasang komponen pencarian bersama pada header web desktop (`variant="dark"`) dan drawer **Menu Aplikasi** mobile (`variant="light" inline-dropdown`) dengan debounce `500ms` agar ketikan halus tanpa lag.
   - Menggunakan skor kemiripan berjenjang (exact → awalan kata → substring → multi-kata → *fuzzy subsequence* untuk perkiraan typo) untuk menampilkan rekomendasi terkelompok (*Gampong & Kecamatan*, *Indikator & Lapisan Peta*, dan *Lokasi & Objek di Peta*), navigasi keyboard (`↑`/`↓`/`Enter`/`Esc`), klik-luar, dan saran kata kunci cepat saat kosong.
