# Catatan Eksperimen & Pembelajaran Proyek

## 2026-12-07 — Peta Leaflet Collapse `0px` karena CSS Unlayered di Tailwind CSS v4

- **Konteks / Tujuan:** Mengatasi kanvas peta Leaflet pada [SpatialDrawMap.vue](apps/frontend/src/components/SpatialDrawMap.vue) dan modal/dashboard terkait yang tampil kosong (`0px` tinggi) setelah redesign styling Tailwind CSS v4 (`@import "tailwindcss";`).
- **Hipotesis:** Aturan CSS unlayered `.leaflet-container { width: 100%; height: 100%; }` (dan `.gov-*`) yang ditulis setelah `@import "tailwindcss";` di [main.css](apps/frontend/src/assets/main.css) mengalahkan `@layer utilities` (`h-[490px]`, `h-[400px]`, `h-[420px]`, `pl-9`), sehingga Leaflet mengambil `height: 100%` dari parent bertinggi `auto` lalu runtuh ke `0px`.
- **Tindakan:**
  1. Memindahkan seluruh kelas `.gov-*` ke dalam `@layer components { ... }` di [main.css](apps/frontend/src/assets/main.css).
  2. Menghapus `width: 100%; height: 100%;` dari `.leaflet-container` serta membatasi `transform-style: preserve-3d` hanya pada `.map-3d-canvas.is-3d`.
  3. Memberikan wrapper tinggi eksplisit + `.map-wrapper-isolate` di [SpatialDrawMap.vue](apps/frontend/src/components/SpatialDrawMap.vue), `min-h-[420px]` di [MapCanvas.vue](apps/frontend/src/components/MapCanvas.vue), serta `ResizeObserver` + `requestAnimationFrame(() => map?.invalidateSize())`.
- **Hasil Teramati:** Kompilasi TypeScript (`vue-tsc`), linter (`oxlint` & `eslint`), unit test Vitest, dan `vite build` terverifikasi pada sesi perbaikan; rendering visual langsung di browser disiapkan untuk dicek user pada lingkungan running app.
- **Kesimpulan:** Pada Tailwind CSS v4, semua custom component styles wajib masuk `@layer components`, aturan base masuk `@layer base`, dan `.leaflet-container` tidak boleh diberi `height: 100%` unlayered bila elemen target memakai utility tinggi seperti `h-[490px]`.
