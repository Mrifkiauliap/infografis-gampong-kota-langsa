# 🌊 Sistem Informasi Geospasial & Infografis Gampong Pesisir Kota Langsa
### 🏆 Program Kreativitas Mahasiswa (PKM) 2026 — Universitas Samudra (Fakultas Sains & Teknologi)
> **Tema Proyek:** *Satu Sehat, Maju untuk Berdampak — Digitalisasi Geospasial & Infografis Wilayah Pesisir*  
> **Lokasi Fokus:** Kota Langsa, Provinsi Aceh, Indonesia (5 Gampong Sasaran)

---

## 📖 DAFTAR ISI
1. [Konsep Awal & Kejelasan Proyek (Pre-Project Overview)](#-1-konsep-awal--kejelasan-proyek-pre-project-overview)
2. [Seperti Apa Web Ini? (Gambaran Visual & Filosofi Antarmuka)](#-2-seperti-apa-web-ini-gambaran-visual--filosofi-antarmuka)
3. [Alur Perancangan & Pembuatan Sistem (Step-by-Step Development Flow)](#-3-alur-perancangan--pembuatan-sistem-step-by-step-development-flow)
4. [Sasaran 5 Gampong & Validasi Resmi BIG](#-4-sasaran-5-gampong--validasi-resmi-big)
5. [Cara Cepat Menjalankan Aplikasi](#-5-cara-cepat-menjalankan-aplikasi)
6. [Struktur Detail Antarmuka (3 Kolom Utama)](#-6-struktur-detail-antarmuka-3-kolom-utama)
7. [Panduan Penggunaan Panel Admin (Wadah Data Lapangan)](#-7-panduan-penggunaan-panel-admin-wadah-data-lapangan)
8. [Spesifikasi Teknis & Arsitektur Sistem](#-8-spesifikasi-teknis--arsitektur-sistem)

---

## 📌 1. Konsep Awal & Kejelasan Proyek (Pre-Project Overview)

### 🎯 A. Latar Belakang & Urgensi Pembuatan
Kota Langsa merupakan kota maritim strategis di pesisir timur Provinsi Aceh yang berhadapan langsung dengan perairan internasional Selat Malaka. Wilayah pesisirnya kaya akan ekosistem hutan bakau (*mangrove*) dan aktivitas nelayan, namun menyimpan kerentanan ekologis yang tinggi:
* **Abrasi Pesisir:** Pengikisan daratan tepi laut yang terus mendegradasi tambak dan pemukiman warga pesisir.
* **Banjir Pasang (Rob):** Luapan musiman air laut yang menggenangi sarana gampong dan jalur transportasi lokal.
* **Kualitas Air Payau:** Tingkat salinitas, pH, kekeruhan, dan kebersihan air muara yang menentukan keberhasilan tambak perikanan dan sanitasi lingkungan.
* **Kelestarian Mangrove:** Degradasi sabuk hijau (*green belt*) yang membutuhkan pemantauan zonasi konservasi secara berkesinambungan.

**Permasalahan Nyata di Lapangan:**
Sebelum sistem ini dibuat, data kerentanan pesisir dan capaian pembangunan desa di Kota Langsa umumnya tersimpan secara **tercecer, berupa dokumen teks/PDF panjang yang kaku, atau belum terpetakan dalam koordinat spasial bumi yang presisi**. Kondisi ini menimbulkan kelemahan:
1. Masyarakat dan pemuda gampong kesulitan memahami peta risiko bencana di sekitarnya.
2. Perangkat gampong (Geuchik) belum memiliki media digital interaktif untuk musyawarah perencanaan pembangunan (*Musrenbang*) berbasis bukti spasial.
3. Tim peneliti PKM kesulitan mempublikasikan data hasil observasi dan pengujian lapangan agar dapat langsung dirasakan manfaatnya oleh mitra dan pengambil kebijakan.

### 💡 B. Tujuan & Solusi Sistem
Sistem ini hadir untuk menjembatani persoalan tersebut melalui platform **Web Dashboard Geospasial Satu Halaman (*Single-Page Interactive Geospatial Dashboard*)** yang memiliki fungsi sentral:
1. **Wadah Data Dinamis (*Dynamic Data Container*):** Sistem tidak mengunci data tiruan statis, melainkan dirancang fleksibel sebagai wadah penginputan data primer hasil survei lapangan tim PKM (titik uji kualitas air, foto lapangan abrasi, skor SDGs Desa, statistik penduduk).
2. **Penerjemah Data Menjadi Infografis Interaktif:** Mengubah kumpulan koordinat GPS dan tabel angka rumit menjadi infografis visual yang komunikatif, menarik, dan langsung bisa dieksplorasi hanya dengan mengeklik ikon di peta.
3. **Peta Nyata Terverifikasi BIG & Google Satelit:** Menampilkan citra satelit asli resolusi tinggi Google Maps yang dilengkapi nama jalan dan lorong resmi dalam Bahasa Indonesia serta batas administrasi dari Badan Informasi Geospasial (BIG).

---

## 🖥️ 2. Seperti Apa Web Ini? (Gambaran Visual & Filosofi Antarmuka)

Sistem ini didesain menggunakan tata letak **Satu Layar Penuh 3 Kolom (*Full-Screen Three-Column Layout*)** tanpa navigasi berpindah halaman (*zero page-reloads*), memberikan pengalaman pengguna yang mulus, responsif, dan profesional:

```
+---------------------------------------------------------------------------------------------------------+
|  HEADER: [Logo PKM - FST Universitas Samudra]  [Pilih Gampong: Dropdown v]  [Status Live]  [Kelola Data] |
+------------------------+--------------------------------------------------------+-----------------------+
|  KOLOM KIRI (280px)    |  KOLOM TENGAH (PETA SATELIT UTAMA - INTERAKTIF)        |  KOLOM KANAN (340px)  |
|                        |                                                        |                       |
|  FILTER LAPISAN PETA:  |  * Google Maps Satelit Hybrid Asli (Jalan/Nama Resmi)  |  PROFIL DESA & SDGS:  |
|  [v] Batas BIG Gampong |  * Pin Interaktif Berdenyut (Air, Abrasi, Rumah, dll.) |  - Identitas Gampong  |
|  [v] Ancaman Bencana   |  * Mode 3D Infografis (Elevasi Pin 3D & Satelit HD)   |  - Galeri Dokumentasi |
|  [v] Hutan Mangrove    |  * Kontrol Peta (Pusatkan, Zoom In/Out, Toggle 3D)    |  - Skor SDGs Desa     |
|  [v] Titik Uji Air     |  * Klik Pin -> Jendela Modal Infografis Muncul        |  - Statistik Wilayah  |
|  [v] Infrastruktur     |  * HUD Ketinggian & Akses Cepat Google Earth 3D        |  - Indikator Kunci    |
|  [v] Inovasi Biomassa  |                                                        |                       |
|  -- Slider Opasitas -- |                                                        |                       |
|  -- Pilihan Basemap -- |                                                        |                       |
+------------------------+--------------------------------------------------------+-----------------------+
|  FOOTER: Hak Cipta PKM 2026 | Sumber Resmi: BIG & Pemko Langsa | Koordinat Kursor | Status Sistem Siap |
+---------------------------------------------------------------------------------------------------------+
```

### ✨ Alur Interaksi Pengguna (*User Experience Flow*):
1. **Pemilihan Gampong Instan:** Memilih nama gampong pada dropdown di header akan memicu animasi kamera terbang (*smooth fly-to camera*) langsung menuju koordinat gampong tersebut, sekaligus memperbarui profil, statistik penduduk, foto galeri, dan capaian SDGs di panel kanan secara serentak.
2. **Penyaringan Lapisan Informasi (*Layer Filtering*):** Pengguna dapat mengaktifkan atau menonaktifkan lapisan tertentu di panel kiri (misal: hanya ingin melihat zona risiko abrasi dan batas mangrove).
3. **Klik Marker untuk Membuka Infografis Lapangan:** Saat salah satu ikon di peta diklik (misalnya titik uji air atau zona abrasi), sistem memunculkan jendela modal infografis lengkap yang memuat:
   * Foto dokumentasi lapangan asli.
   * Parameter numerik (pH, kekeruhan NTU, salinitas, mundurnya garis pantai, jumlah KK terdampak).
   * Narasi temuan analisis lapangan.
   * Rekomendasi solusi teknis dan langkah mitigasi terpadu.
4. **Mode 3D Infografis Satelit (Anti-Blackout):**
   * Mengklik tombol **"3D"** di kiri bawah peta akan mengaktifkan mode elevasi inspeksi tinggi:
   * Kamera melakukan zoom elevasi dinamis (*Zoom 17*).
   * Marker bertransformasi menjadi **Pin 3D Melayang** dengan tiang neon vertikal, animasi radar tanah, dan bayangan kontak tanah.
   * Citra satelit Google Maps dipertajam (*HD Contrast & Saturation Booster*) tanpa pernah mengalami bug layar hitam.
   * Tersedia tombol tautan cepat **Google Earth 3D** untuk melihat model fotogrametri 3D Kota Langsa.
5. **Pengelolaan Data Lapangan Mandiri (Panel Admin):**
   * Tim peneliti dapat mengklik tombol **"Kelola Data (Admin)"** untuk memperbarui profil desa, mengubah skor SDGs, menambahkan titik pengamatan baru lengkap dengan foto dan parameter, serta mencadangkan/memuat database dalam format file JSON.

---

## 🔄 3. Alur Perancangan & Pembuatan Sistem (Step-by-Step Development Flow)

Sistem ini dikembangkan melalui 8 tahapan siklus terstruktur (*system development lifecycle*) dari perumusan ide hingga pengujian akhir:

```
[Tahap 1: Analisis Kebutuhan & Konseptualisasi UI/UX (Acuan contoh_sistem.png)]
                                       │
                                       ▼
[Tahap 2: Riset & Ekstraksi Data Spasial Resmi BIG (Folder LapakGIS Langsa)]
                                       │
                                       ▼
[Tahap 3: Pemilihan Arsitektur Teknologi (Portabel Standalone React + Leaflet)]
                                       │
                                       ▼
[Tahap 4: Integrasi Basemap Google Maps Satelit Hybrid Bahasa Indonesia]
                                       │
                                       ▼
[Tahap 5: Implementasi Interaktivitas Marker & Komponen Modal Infografis]
                                       │
                                       ▼
[Tahap 6: Rekayasa Mode 3D Infografis Isometrik & Pencegahan Bug Blackout]
                                       │
                                       ▼
[Tahap 7: Pembuatan Panel Manajemen Data Admin (LocalStorage + JSON Backup)]
                                       │
                                       ▼
[Tahap 8: Pengujian Fungsionalitas Lintas Peramban & Dokumentasi Lengkap]
```

### Rincian Setiap Tahapan Pembuatan:

* **Tahap 1: Analisis Kebutuhan & Konseptualisasi UI/UX**
  * Mengkaji dokumen acuan visual pada file `contoh_sistem.png` yang mengedepankan tata letak dasbor satu halaman 3 kolom.
  * Menetapkan bahwa seluruh konten, menu navigasi, label tombol, dan istilah teknis harus menggunakan **100% Bahasa Indonesia baku** yang mudah dipahami oleh masyarakat dan sesuai pedoman PKM Dikti serta indikator SDGs Desa Kemendes PDTT.

* **Tahap 2: Riset & Ekstraksi Data Spasial Resmi BIG**
  * Mengeksplorasi kumpulan berkas shapefile geospasial resmi Kota Langsa pada folder `[Lapak GIS.com] KAB_LANGSA`.
  * Mengekstrak posisi titik pusat pemerintahan gampong (*Kantor Geuchik*) dari shapefile `PEMERINTAHAN_PT_50K.shp`.
  * Memetakan koordinat batas administrasi kecamatan dan gampong dari shapefile `ADMINISTRASIKECAMATAN_AR_50K.shp`.
  * Memvalidasi koordinat kelima gampong agar presisi secara geografis pada posisi nyata di permukaan bumi.

* **Tahap 3: Pemilihan Arsitektur Teknologi (Portabel Standalone)**
  * **Keputusan Desain Kunci:** Aplikasi dirancang bersifat **mandiri (*standalone single-page web app*)**.
  * Alasan: Memastikan kemudahan demonstrasi saat presentasi PKM, monev, atau pameran ilmiah. Aplikasi dapat dijalankan di laptop mana saja cukup dengan mengklik dua kali file `index.html` tanpa memerlukan instalasi Node.js, database server terpisah, ataupun koneksi intranet lokal yang rumit.
  * Komponen teknologi: **React 18** (reaktivitas UI), **Leaflet 1.9.4** (mesin pemetaan spasial), dan **Tailwind CSS** (desain modern).

* **Tahap 4: Integrasi Basemap Google Maps Satelit Hybrid**
  * Mengintegrasikan basemap **Google Maps Satelit Hybrid (`lyrs=y`)** sebagai basemap utama. Keunggulannya: menampilkan kenampakan satelit asli (tambak, garis pantai, atap rumah warga, muara sungai) sekaligus mempertahankan nama-nama jalan protokol (Jl. Medan - Banda Aceh, Jl. Ahmad Yani), lorong gampong, dan toponimi tempat penting dalam Bahasa Indonesia.
  * Menambahkan 4 pilihan basemap alternatif: Esri World Imagery, Google Maps Jalan Vektor, OpenStreetMap, dan Peta Topografi.

* **Tahap 5: Implementasi Interaktivitas Marker & Modal Infografis**
  * Merancang marker interaktif berdenyut (*pulsing radar*) dengan pembedaan warna tematik: Biru (Kualitas Air), Merah (Abrasi), Biru Tua (Banjir/Rob), Oranye (Fasilitas & Pemukiman), Kuning (Inovasi Biomassa PKM), dan Hijau/Ungu (Kantor Geuchik).
  * Membangun komponen jendela modal infografis yang muncul saat marker diklik, lengkap dengan galeri foto, tabel parameter hasil uji, uraian kondisi riil, dan rekomendasi mitigasi.

* **Tahap 6: Rekayasa Mode 3D Infografis Bebas Bug**
  * Menganalisis kendala umum Leaflet pada peramban Chromium di mana manipulasi CSS `rotateX` menyebabkan ubin citra satelit menghilang/hitam (*compositor frustum culling*).
  * Membangun solusi **Elevasi Pin 3D Isometrik**: Di mode 3D, marker bertransformasi menjadi pin 3D melayang dengan tiang neon vertikal, radar tanah berdenyut, elevasi kamera dinamis (*Zoom 17*), dan penajaman kontras satelit HD tanpa memotong ubin peta.
  * Menambahkan tombol integrasi **Google Earth 3D** untuk eksplorasi fotogrametri 3D Kota Langsa.

* **Tahap 7: Pembuatan Panel Admin (CRUD & Cadangan JSON)**
  * Membangun modal panel admin multi-tab untuk mempermudah tim surveyor mengedit data profil, menggeser skor SDGs (0-100), menambah atau menghapus titik pantau baru di peta.
  * Mengintegrasikan penyimpanan lokal otomatis (*LocalStorage*) dan fitur ekspor/impor file `.json` agar data penelitian dapat dibagikan dan dicadangkan dengan aman.

* **Tahap 8: Pengujian & Dokumentasi Final**
  * Menguji responsivitas antarmuka dan interaktivitas pada peramban Google Chrome, Microsoft Edge, dan Mozilla Firefox.
  * Menyusun dokumentasi lengkap di file `README.md` sebagai panduan penggunaan dan pemahaman alur kerja bagi seluruh anggota tim dan mitra.

---

## 📍 4. Sasaran 5 Gampong & Validasi Resmi BIG

Sistem ini memfokuskan pemetaan tematik pada **5 gampong di Kota Langsa** yang memiliki keterkaitan erat dengan isu pesisir, lingkungan, dan inovasi sains-teknologi. Koordinat kantor geuchik dan batas wilayah telah **divalidasi 100% menggunakan data shapefile resmi Badan Informasi Geospasial (BIG)**:

| No | Gampong | Kecamatan | Koordinat Kantor Geuchik (Lintang, Bujur) | Sumber Validasi Data |
|:---|:---|:---|:---|:---|
| 1 | **Gampong Sidodadi** | Langsa Lama | `4.461654° N, 97.967966° E` | `PEMERINTAHAN_PT_50K.shp` & `ADMINISTRASIKECAMATAN_AR_50K.shp` |
| 2 | **Gampong Sidorejo** | Langsa Lama | `4.463718° N, 97.969976° E` | `PEMERINTAHAN_PT_50K.shp` & `ADMINISTRASIKECAMATAN_AR_50K.shp` |
| 3 | **Gampong Pondok Pabrik** | Langsa Lama | `4.464849° N, 97.963491° E` | `PEMERINTAHAN_PT_50K.shp` & `ADMINISTRASIKECAMATAN_AR_50K.shp` |
| 4 | **Gampong Pondok Keumuning** | Langsa Lama | `4.464205° N, 97.943323° E` | `PEMERINTAHAN_PT_50K.shp` & `ADMINISTRASIKECAMATAN_AR_50K.shp` |
| 5 | **Gampong Sungai Pauh (Induk)** | Langsa Barat | `4.478033° N, 97.979597° E` | `PEMERINTAHAN_PT_50K.shp` & `ADMINISTRASIKECAMATAN_AR_50K.shp` |

*Seluruh koordinat di atas terintegrasi dengan penanda Kantor Geuchik resmi, poligon batas wilayah administrasi, serta titik-titik observasi lapangan di masing-masing gampong.*

---

## 🌟 5. Cara Cepat Menjalankan Aplikasi

Aplikasi ini bersifat **portabel dan mandiri (*standalone*)**:
1. Cukup buka file **`index.html`** langsung di peramban web Anda (Google Chrome, Microsoft Edge, Mozilla Firefox) dengan cara klik dua kali.
2. Tidak memerlukan instalasi server lokal (Apache/Nginx) atau konfigurasi database rumit.
3. Seluruh perubahan data otomatis tersimpan di memori lokal peramban (*LocalStorage*) dan dapat diunduh dalam format berkas `.json`.

---

## 🧭 6. Struktur Detail Antarmuka (3 Kolom Utama)

### A. Header (Bagian Atas)
* **Identitas & Logo:** *MUARA SAINTEK PKM 2026 - Satu Sehat, Maju untuk Berdampak* (FST Universitas Samudra).
* **Dropdown Pemilih Gampong:** Beralih instan antar 5 gampong dengan animasi kamera terbang (*smooth fly-to*).
* **Indikator Live Data:** Status aktif koneksi sensor dan pemantauan pesisir.
* **Tombol Kelola Data (Admin):** Membuka panel penginputan dan pengelolaan data lapangan.

### B. Kolom Kiri: Lapisan Peta (*Map Layers Filter*)
* **Batas Administrasi & Pemerintahan (Resmi BIG):**
  * Batas Wilayah Gampong (Poligon garis batas wilayah BIG).
  * Kantor Geuchik (Titik presisi kantor pemerintahan gampong dari shapefile BIG).
* **Ancaman Bencana (Risiko):**
  * Risiko Abrasi (Layer poligon & titik sempadan pantai rawan erosi).
  * Risiko Banjir (Cekungan luapan air).
  * Risiko Rob / Pasang Air Laut (Genangan musiman pasang purnama).
* **Keanekaragaman & Ekosistem:**
  * Biodiversitas Pesisir & Konservasi Hutan Mangrove (Sabuk hijau alami).
* **Kualitas Air:**
  * Titik Pantau Kualitas Air Muara dan Saluran Payau.
* **Infrastruktur & Perencanaan:**
  * Fasilitas Publik, Pemukiman Warga & Masterplan Tata Ruang Gampong.
* **Teknologi & Inovasi:**
  * Prototipe Teknologi Biomassa & Energi Terbarukan PKM.
* **Slider Transparansi Layer:** Pengatur ketebalan transparansi overlay (10% - 100%).
* **Pemilih Basemap (Pilihan Peta Lengkap):**
  * Google Maps Satelit Hybrid (Default), Esri Citra Satelit, Google Maps Jalan Vektor, OpenStreetMap, dan Peta Topografi.

### C. Kolom Tengah: Peta Infografis Interaktif
* **Citra Satelit Nyata Google Maps:** Menampilkan lanskap nyata Kota Langsa dan pesisir Selat Malaka lengkap dengan nama jalan protokol, lorong gampong, dan fasilitas umum.
* **Ikon Interaktif Berdenyut (*Pulsing Radar Markers*):**
  * Ikon Tetes Air Biru: Titik Uji Kualitas Air Muara.
  * Ikon Segitiga Merah: Zona Bahaya Abrasi Pesisir.
  * Ikon Rumah Oranye: Fasilitas & Pemukiman Warga.
  * Ikon Petir Kuning: Inovasi Biomassa & Energi Bersih PKM.
  * Ikon Gedung Ungu: Kantor Geuchik Resmi (Pusat Pemerintahan Gampong).
* **Jendela Modal Infografis Lengkap:** Klik pada ikon apa pun di peta untuk memunculkan foto lapangan, tabel parameter uji, narasi temuan, dan rekomendasi mitigasi terpadu.
* **Kontrol Peta Floating:** Tombol pusatkan lokasi gampong, perbesar (+), perkecil (-), dan toggle **Mode 3D Infografis Satelit**.

### D. Kolom Kanan: Profil Desa & Data Tematik
* **Identitas Wilayah:** Nama Gampong, Kecamatan, klasifikasi status desa, dan narasi profil gampong.
* **Galeri Dokumentasi:** Foto-foto kondisi aktual lingkungan gampong.
* **Skor SDG Desa (Sesuai Standar Kemendes PDTT):**
  * Desa Tanpa Kemiskinan, Desa Sehat & Sejahtera, Air Bersih & Sanitasi Layak, Energi Bersih & Terbarukan, Ekosistem Lautan/Daratan Desa, dll.
  * Tombol **"Lihat Detail SDGs"** untuk membuka rincian capaian target dan indikator SDGs.
* **Statistik Utama:** Luas Wilayah (km²), Jumlah Penduduk (jiwa), Kepala Keluarga (KK), Garis Pantai (km), dan Luas Mangrove (ha).
* **Indikator Kunci:** Bilah persentase (*progress bar*) tutupan mangrove, rasio abrasi, risiko banjir, kualitas air, dan kesiapan infrastruktur.

### E. Footer (Bagian Bawah)
* Hak cipta tim PKM & Universitas Samudra.
* Sumber data resmi (BIG, KLHK, BMKG, Pemko Langsa, Survei Lapangan).
* Pembacaan koordinat posisi kursor mouse secara *real-time* (Lintang / Bujur).
* Indikator status kesiapan sistem.

---

## 🛠️ 7. Panduan Penggunaan Panel Admin (Wadah Data Lapangan)

Sistem ini dirancang sebagai **wadah dinamis** tempat tim peneliti PKM dapat menuangkan data survei lapangan secara mandiri:

1. Klik tombol **"Kelola Data (Admin)"** di pojok kanan atas header.
2. **Tab 1: Profil & SDGs:**
   * Pilih gampong yang ingin diperbarui datanya.
   * Edit deskripsi wilayah, status desa, dan angka statistik terbaru (Luas, Penduduk, KK, Garis Pantai, Mangrove).
   * Geser *slider* skor SDGs Desa (skala 0 - 100) dan persentase indikator kunci sesuai temuan lapangan.
3. **Tab 2: Titik Peta:**
   * Tambahkan titik pengamatan baru: masukkan judul titik, kategori (kualitas air, abrasi, pemukiman, dll.), koordinat latitude & longitude, tautan foto, serta narasi temuan dan rekomendasi.
   * Titik baru akan langsung muncul sebagai ikon interaktif di atas peta gampong.
   * Admin juga dapat menghapus titik pengamatan yang sudah tidak relevan.
4. **Tab 3: Ekspor / Impor JSON:**
   * **Unduh File JSON Data PKM:** Untuk mencadangkan (*backup*) seluruh data ke komputer atau diserahkan ke dosen pembimbing/mitra desa.
   * **Impor Data dari File JSON:** Memuat file cadangan data dari anggota tim lain.
   * **Reset ke Data Awal:** Mengembalikan data ke konfigurasi standar awal Kota Langsa jika diperlukan.
5. Klik **"Terapkan Perubahan"** untuk langsung memperbarui tampilan dasbor secara instan.

---

## 💻 8. Spesifikasi Teknis & Arsitektur Sistem

* **Frontend Engine:** React 18 (Standalone via CDN & Modular JSX Component Architecture).
* **Styling Framework:** Tailwind CSS dengan kustomisasi Glassmorphism, Palet Warna Geospasial, dan Animasi CSS.
* **Geospatial Map Library:** Leaflet JS 1.9.4.
* **Basemap Tile Server:** Google Maps Satelit Hybrid Tile Service (`https://mt{s}.google.com/vt/lyrs=y&x={x}&y={y}&z={z}`).
* **Data Storage:** Client-Side Reactive State + Browser LocalStorage + JSON Export/Import Interchange.
* **Sumber Data Batas Spasial:** Badan Informasi Geospasial (BIG) Republik Indonesia — Shapefile Kota Langsa 50K.
* **Peramban yang Didukung:** Google Chrome, Microsoft Edge, Mozilla Firefox, Opera, Safari (Desktop & Laptop).

---
*Dikembangkan dengan penuh dedikasi oleh Tim PKM Universitas Samudra 2026 untuk kemajuan dan ketahanan wilayah pesisir Kota Langsa, Aceh.*
