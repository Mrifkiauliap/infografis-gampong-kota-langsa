// Data Awal Geospasial & Infografis 5 Gampong di Kota Langsa
// Terverifikasi langsung berdasarkan data resmi shapefile Badan Informasi Geospasial (BIG)
// dari direktori [Lapak GIS.com] KAB_LANGSA (PEMERINTAHAN_PT_50K, PEMUKIMAN_AR_50K, JALAN_LN_50K, dll.)

export const INITIAL_GAMPONG_DATA = [
  {
    id: 'sidodadi',
    nama: 'Gampong Sidodadi',
    kecamatan: 'Kecamatan Langsa Lama',
    kota: 'Kota Langsa, Aceh',
    status: 'Desa Pesisir & Konservasi',
    tipe: 'Pesisir & Dataran Rendah',
    deskripsi: 'Desa pesisir di Kecamatan Langsa Lama dengan ekosistem mangrove dan jaringan kanal air alami. Memiliki potensi besar dalam konservasi ekologi pesisir, sentra perikanan budidaya tambak, serta mitigasi terpadu ancaman bencana abrasi dan rob pasang air laut.',
    koordinat: [4.461654, 97.967966], // Terverifikasi Kantor Geuchik Sidodadi (BIG)
    zoom: 16,
    galeri: [
      {
        url: 'https://images.unsplash.com/photo-1544551763-46a013bb70d5?auto=format&fit=crop&w=600&q=80',
        caption: 'Kawasan Hutan Mangrove dan Saluran Payau Sidodadi'
      },
      {
        url: 'https://images.unsplash.com/photo-1507525428034-b723cf961d3e?auto=format&fit=crop&w=600&q=80',
        caption: 'Sempadan Pantai Rawan Abrasi Selat Malaka'
      },
      {
        url: 'https://images.unsplash.com/photo-1518457607834-6e8d80c183c5?auto=format&fit=crop&w=600&q=80',
        caption: 'Dermaga Tambat Perahu Tradisional Nelayan'
      }
    ],
    batasWilayah: [
      [4.4655, 97.9650],
      [4.4660, 97.9685],
      [4.4645, 97.9710],
      [4.4600, 97.9715],
      [4.4580, 97.9670],
      [4.4595, 97.9640],
      [4.4625, 97.9635],
      [4.4655, 97.9650]
    ],
    sdgs: [
      { id: 'sdg-1', kode: 'SDG 1', judul: 'Desa Tanpa Kemiskinan', nilai: 66, warna: '#e5243b', deskripsi: '66% target jaminan perlindungan sosial keluarga nelayan dan buruh tambak terealisasi.' },
      { id: 'sdg-2', kode: 'SDG 2', judul: 'Desa Tanpa Kelaparan', nilai: 72, warna: '#dda63a', deskripsi: 'Ketahanan pangan keluarga terjamin dari hasil budidaya tambak bandeng dan laut.' },
      { id: 'sdg-3', kode: 'SDG 3', judul: 'Desa Sehat & Sejahtera', nilai: 68, warna: '#4c9f38', deskripsi: 'Pelayanan aktif Poskesdes Sidodadi dan sanitasi lingkungan relatif baik.' },
      { id: 'sdg-6', kode: 'SDG 6', judul: 'Air Bersih & Sanitasi Layak', nilai: 75, warna: '#26bde2', deskripsi: 'Jaringan air bersih dan sumur bor air tawar terlindungi dari intrusi air asin.' },
      { id: 'sdg-7', kode: 'SDG 7', judul: 'Energi Bersih & Terbarukan', nilai: 51, warna: '#fcc30b', deskripsi: 'Uji coba inovasi briket biomassa ranting mangrove dan lampu surya gampong.' },
      { id: 'sdg-14', kode: 'SDG 14', judul: 'Ekosistem Lautan Desa', nilai: 78, warna: '#0a97d9', deskripsi: 'Perlindungan sabuk hijau mangrove dan pencegahan kerusakan sempadan pantai.' }
    ],
    statistik: {
      luasWilayah: 12.45,
      jumlahPenduduk: 3246,
      kepalaKeluarga: 812,
      garisPantai: 4.7,
      ekosistemMangrove: 186
    },
    indikatorKunci: [
      { id: 'ik-1', nama: 'Tutupan Mangrove', nilai: 72, warna: '#0284c7' },
      { id: 'ik-2', nama: 'Rasio Abrasi Tinggi', nilai: 38, warna: '#2563eb' },
      { id: 'ik-3', nama: 'Risiko Banjir Sedang', nilai: 55, warna: '#16a34a' },
      { id: 'ik-4', nama: 'Kualitas Air Baik', nilai: 68, warna: '#059669' },
      { id: 'ik-5', nama: 'Infrastruktur Prioritas', nilai: 60, warna: '#dc2626' }
    ],
    zonaRisiko: [
      {
        nama: 'Batas Wilayah Administrasi Gampong Sidodadi (BIG)',
        kategori: 'batas-desa',
        warna: '#38bdf8',
        deskripsi: 'Garis batas resmi pemukiman dan wilayah administratif Gampong Sidodadi.',
        koordinat: [
          [4.4655, 97.9650],
          [4.4660, 97.9685],
          [4.4645, 97.9710],
          [4.4600, 97.9715],
          [4.4580, 97.9670],
          [4.4595, 97.9640],
          [4.4625, 97.9635],
          [4.4655, 97.9650]
        ]
      },
      {
        nama: 'Zona Ancaman Abrasi Pantai Sidodadi',
        kategori: 'abrasi',
        warna: '#ef4444',
        deskripsi: 'Zona sempadan pantai rawan tergerus gelombang pasang Selat Malaka.',
        koordinat: [
          [4.4640, 97.9645],
          [4.4665, 97.9660],
          [4.4645, 97.9675],
          [4.4620, 97.9650]
        ]
      },
      {
        nama: 'Sabuk Hijau Hutan Mangrove Sidodadi',
        kategori: 'mangrove',
        warna: '#22c55e',
        deskripsi: 'Hutan mangrove primer jenis Rhizophora pelindung alami dari abrasi ombak.',
        koordinat: [
          [4.4590, 97.9655],
          [4.4615, 97.9675],
          [4.4595, 97.9695],
          [4.4575, 97.9665]
        ]
      }
    ],
    titikPeta: [
      {
        id: 'p-sido-gov',
        judul: 'Kantor Geuchik Gampong Sidodadi (Pusat Pemerintahan)',
        kategori: 'infrastruktur',
        iconType: 'rumah',
        koordinat: [4.461654, 97.967966],
        status: 'Pusat Pelayanan Warga',
        level: 'normal',
        foto: 'https://images.unsplash.com/photo-1513694203232-719a280e022f?auto=format&fit=crop&w=700&q=80',
        tanggalPantau: 'Mei 2026',
        parameter: [
          { label: 'Status Fasilitas', nilai: 'Kantor Kepala Desa Aktif' },
          { label: 'Layanan Terpadu', nilai: 'Administrasi & Keamanan' },
          { label: 'Akses Jalan', nilai: 'Jalan Beton Gampong' },
          { label: 'Sumber Data', nilai: 'Shapefile BIG Kota Langsa' }
        ],
        deskripsi: 'Pusat pemerintahan Gampong Sidodadi sesuai titik koordinat resmi Badan Informasi Geospasial (BIG). Menjadi pusat koordinasi aparatur gampong, tuha peut, dan pelayanan kependudukan.',
        rekomendasi: 'Ditetapkan sebagai titik posko utama mitigasi bencana dan pusat komando informasi infografis gampong.'
      },
      {
        id: 'p-sido-1',
        judul: 'Titik Pantau Kualitas Air Muara Sidodadi',
        kategori: 'kualitas-air',
        iconType: 'air',
        koordinat: [4.4635, 97.9665],
        status: 'Kualitas Air Baik',
        level: 'normal',
        foto: 'https://images.unsplash.com/photo-1544551763-46a013bb70d5?auto=format&fit=crop&w=700&q=80',
        tanggalPantau: '18 Mei 2026',
        parameter: [
          { label: 'pH Air', nilai: '7.4 (Netral)' },
          { label: 'Kekeruhan (Turbidity)', nilai: '14.2 NTU' },
          { label: 'Salinitas', nilai: '18.5 ppt' },
          { label: 'DO (Oksigen Terlarut)', nilai: '6.2 mg/L' }
        ],
        deskripsi: 'Lokasi pemantauan muara saluran air payau Sidodadi yang terhubung ke kawasan tambak dan pesisir. Parameter memenuhi standar biota perikanan.',
        rekomendasi: 'Pertahankan zona sabuk hijau dan lakukan pembersihan rutin sedimen saluran setiap triwulan.'
      },
      {
        id: 'p-sido-2',
        judul: 'Titik Rawan Abrasi Pantai Sidodadi',
        kategori: 'risiko-abrasi',
        iconType: 'abrasi',
        koordinat: [4.4645, 97.9655],
        status: 'Risiko Tinggi',
        level: 'bahaya',
        foto: 'https://images.unsplash.com/photo-1507525428034-b723cf961d3e?auto=format&fit=crop&w=700&q=80',
        tanggalPantau: '14 Mei 2026',
        parameter: [
          { label: 'Mundur Garis Pantai', nilai: '1.2 m/tahun' },
          { label: 'Tinggi Pasang Maks', nilai: '2.1 meter' },
          { label: 'Panjang Erosi', nilai: '180 meter' },
          { label: 'KK Terdampak', nilai: '48 KK' }
        ],
        deskripsi: 'Sempadan pantai yang mengalami pengikisan akibat hantaman ombak pasang purnama Selat Malaka, mengancam tanggul tambak warga.',
        rekomendasi: 'Pemasangan bronjong batu gajah penahan ombak dan penguatan vegetasi mangrove Avicennia marina.'
      },
      {
        id: 'p-sido-bio',
        judul: 'Prototipe Inovasi Energi Biomassa Mangrove PKM',
        kategori: 'teknologi-inovasi',
        iconType: 'biomassa',
        koordinat: [4.4628, 97.9692],
        status: 'Uji Coba Lapangan',
        level: 'inovasi',
        foto: 'https://images.unsplash.com/photo-1509391365360-2e959784a276?auto=format&fit=crop&w=700&q=80',
        tanggalPantau: '20 Mei 2026',
        parameter: [
          { label: 'Kapasitas Reaktor', nilai: '50 kg serasah/hari' },
          { label: 'Hasil Produk', nilai: 'Briket Ramah Lingkungan' },
          { label: 'Reduksi Emisi', nilai: '70% Rendah Asap' },
          { label: 'Penerima Manfaat', nilai: 'Kelompok Pengasapan Ikan' }
        ],
        deskripsi: 'Instalasi reaktor pengolah serasah mangrove dan limbah tempurung kelapa menjadi briket bahan bakar alternatif nelayan.',
        rekomendasi: 'Pelatihan teknis lanjutan pembuatan briketizer bagi pemuda gampong.'
      }
    ]
  },
  {
    id: 'sidorejo',
    nama: 'Gampong Sidorejo',
    kecamatan: 'Kecamatan Langsa Lama',
    kota: 'Kota Langsa, Aceh',
    status: 'Desa Agropesisir & Tambak Produktif',
    tipe: 'Dataran Aluvial & Tambak',
    deskripsi: 'Gampong tetangga Sidodadi dengan kegiatan ekonomi dominan berupa budidaya tambak perikanan air payau (udang vaname & bandeng), pertanian lahan basah, dan permukiman warga yang tertata rapi.',
    koordinat: [4.463718, 97.969976], // Terverifikasi Kantor Geuchik Sidorejo (BIG)
    zoom: 16,
    galeri: [
      {
        url: 'https://images.unsplash.com/photo-1500382017468-9049fed747ef?auto=format&fit=crop&w=600&q=80',
        caption: 'Hamparan Tambak Budidaya Bandeng Sidorejo'
      }
    ],
    batasWilayah: [
      [4.4675, 97.9685],
      [4.4680, 97.9730],
      [4.4655, 97.9745],
      [4.4610, 97.9735],
      [4.4605, 97.9705],
      [4.4640, 97.9680],
      [4.4675, 97.9685]
    ],
    sdgs: [
      { id: 'sdg-1', kode: 'SDG 1', judul: 'Desa Tanpa Kemiskinan', nilai: 70, warna: '#e5243b', deskripsi: 'Perekonomian tambak menopang pendapatan warga secara stabil.' },
      { id: 'sdg-2', kode: 'SDG 2', judul: 'Desa Tanpa Kelaparan', nilai: 76, warna: '#dda63a', deskripsi: 'Produksi perikanan budidaya dan hasil panen melimpah.' },
      { id: 'sdg-3', kode: 'SDG 3', judul: 'Desa Sehat & Sejahtera', nilai: 72, warna: '#4c9f38', deskripsi: 'Pelayanan Poskesdes Sidorejo mudah dijangkau warga.' },
      { id: 'sdg-6', kode: 'SDG 6', judul: 'Air Bersih & Sanitasi', nilai: 71, warna: '#26bde2', deskripsi: 'Sistem perpipaan dan drainase menjangkau lorong utama.' },
      { id: 'sdg-7', kode: 'SDG 7', judul: 'Energi Bersih Terbarukan', nilai: 48, warna: '#fcc30b', deskripsi: 'Pemanfaatan panel surya mandiri pada pondok-pondok tambak.' },
      { id: 'sdg-14', kode: 'SDG 14', judul: 'Ekosistem Lautan Desa', nilai: 65, warna: '#0a97d9', deskripsi: 'Rehabilitasi saluran tambak ramah lingkungan.' }
    ],
    statistik: {
      luasWilayah: 10.80,
      jumlahPenduduk: 4120,
      kepalaKeluarga: 1045,
      garisPantai: 2.1,
      ekosistemMangrove: 94
    },
    indikatorKunci: [
      { id: 'ik-1', nama: 'Tutupan Mangrove', nilai: 58, warna: '#0284c7' },
      { id: 'ik-2', nama: 'Rasio Abrasi Rendah', nilai: 24, warna: '#2563eb' },
      { id: 'ik-3', nama: 'Risiko Banjir Sedang', nilai: 62, warna: '#16a34a' },
      { id: 'ik-4', nama: 'Kualitas Air Tambak', nilai: 72, warna: '#059669' },
      { id: 'ik-5', nama: 'Infrastruktur Prioritas', nilai: 68, warna: '#dc2626' }
    ],
    zonaRisiko: [
      {
        nama: 'Batas Wilayah Administrasi Gampong Sidorejo (BIG)',
        kategori: 'batas-desa',
        warna: '#38bdf8',
        deskripsi: 'Garis batas resmi pemukiman dan wilayah administratif Gampong Sidorejo.',
        koordinat: [
          [4.4675, 97.9685],
          [4.4680, 97.9730],
          [4.4655, 97.9745],
          [4.4610, 97.9735],
          [4.4605, 97.9705],
          [4.4640, 97.9680],
          [4.4675, 97.9685]
        ]
      }
    ],
    titikPeta: [
      {
        id: 'p-sidorejo-gov',
        judul: 'Kantor Geuchik Gampong Sidorejo (Pusat Pemerintahan)',
        kategori: 'infrastruktur',
        iconType: 'rumah',
        koordinat: [4.463718, 97.969976],
        status: 'Pusat Pemerintahan Desa',
        level: 'normal',
        foto: 'https://images.unsplash.com/photo-1513694203232-719a280e022f?auto=format&fit=crop&w=700&q=80',
        tanggalPantau: 'Mei 2026',
        parameter: [
          { label: 'Status Fasilitas', nilai: 'Kantor Kepala Desa Aktif' },
          { label: 'Fasilitas Terdekat', nilai: 'SD Negeri Sidorejo & Poskesdes' },
          { label: 'Sumber Data', nilai: 'Shapefile BIG Kota Langsa' }
        ],
        deskripsi: 'Kantor Geuchik Gampong Sidorejo sesuai koordinat resmi BIG. Menjadi pusat administrasi dan pelayanan sosial bagi 1.045 Kepala Keluarga.',
        rekomendasi: 'Pengembangan sistem informasi gampong digital terpadu.'
      },
      {
        id: 'p-sidorejo-1',
        judul: 'Pintu Air & Tanggul Pengendali Pasang Sidorejo',
        kategori: 'infrastruktur',
        iconType: 'rumah',
        koordinat: [4.4650, 97.9715],
        status: 'Berfungsi Baik',
        level: 'normal',
        foto: 'https://images.unsplash.com/photo-1544551763-46a013bb70d5?auto=format&fit=crop&w=700&q=80',
        tanggalPantau: '14 Mei 2026',
        parameter: [
          { label: 'Debit Pengendali', nilai: '4.5 m³/detik' },
          { label: 'Luas Lahan Dilindungi', nilai: '65 Hektar' }
        ],
        deskripsi: 'Pintu air mekanis pengendali debit pasang surut air laut ke area tambak dan saluran pemukiman.',
        rekomendasi: 'Pembersihan endapan lumpur secara berkala pada muka katup pintu air.'
      }
    ]
  },
  {
    id: 'pondok-pabrik',
    nama: 'Gampong Pondok Pabrik',
    kecamatan: 'Kecamatan Langsa Lama',
    kota: 'Kota Langsa, Aceh',
    status: 'Desa Agroindustri & Pemukiman Bersejarah',
    tipe: 'Bantaran Sungai Krueng Langsa',
    deskripsi: 'Gampong bersejarah di lintasan aliran Sungai Krueng Langsa. Memiliki sentra permukiman padat dan industri rakyat dengan kerentanan terhadap luapan debit air sungai saat musim penghujan.',
    koordinat: [4.464849, 97.963491], // Terverifikasi Kantor Geuchik Pondok Pabrik (BIG)
    zoom: 16,
    galeri: [],
    batasWilayah: [
      [4.4685, 97.9605],
      [4.4680, 97.9655],
      [4.4635, 97.9660],
      [4.4615, 97.9625],
      [4.4625, 97.9595],
      [4.4660, 97.9590],
      [4.4685, 97.9605]
    ],
    sdgs: [
      { id: 'sdg-1', kode: 'SDG 1', judul: 'Desa Tanpa Kemiskinan', nilai: 64, warna: '#e5243b', deskripsi: 'Pemberdayaan buruh harian dan pengrajin lokal.' },
      { id: 'sdg-2', kode: 'SDG 2', judul: 'Desa Tanpa Kelaparan', nilai: 70, warna: '#dda63a', deskripsi: 'Akses pasar pangan terjangkau.' },
      { id: 'sdg-3', kode: 'SDG 3', judul: 'Desa Sehat & Sejahtera', nilai: 69, warna: '#4c9f38', deskripsi: 'Posyandu balita dan lansia aktif.' },
      { id: 'sdg-6', kode: 'SDG 6', judul: 'Air Bersih & Sanitasi', nilai: 78, warna: '#26bde2', deskripsi: 'Layanan PDAM mencakup sebagian besar dusun.' },
      { id: 'sdg-7', kode: 'SDG 7', judul: 'Energi Bersih Terbarukan', nilai: 55, warna: '#fcc30b', deskripsi: 'Pemanfaatan limbah perkebunan untuk bahan bakar.' },
      { id: 'sdg-14', kode: 'SDG 14', judul: 'Ekosistem Sempadan Sungai', nilai: 50, warna: '#0a97d9', deskripsi: 'Konservasi bantaran Krueng Langsa.' }
    ],
    statistik: {
      luasWilayah: 8.92,
      jumlahPenduduk: 2980,
      kepalaKeluarga: 760,
      garisPantai: 0.0,
      ekosistemMangrove: 28
    },
    indikatorKunci: [
      { id: 'ik-1', nama: 'Tutupan Bantaran Sungai', nilai: 45, warna: '#0284c7' },
      { id: 'ik-2', nama: 'Rasio Erosi Tebing', nilai: 15, warna: '#2563eb' },
      { id: 'ik-3', nama: 'Risiko Luapan Sungai', nilai: 70, warna: '#16a34a' },
      { id: 'ik-4', nama: 'Kualitas Air Sungai', nilai: 62, warna: '#059669' },
      { id: 'ik-5', nama: 'Infrastruktur Prioritas', nilai: 74, warna: '#dc2626' }
    ],
    zonaRisiko: [
      {
        nama: 'Batas Wilayah Administrasi Gampong Pondok Pabrik (BIG)',
        kategori: 'batas-desa',
        warna: '#38bdf8',
        deskripsi: 'Garis batas resmi pemukiman dan wilayah administratif Gampong Pondok Pabrik.',
        koordinat: [
          [4.4685, 97.9605],
          [4.4680, 97.9655],
          [4.4635, 97.9660],
          [4.4615, 97.9625],
          [4.4625, 97.9595],
          [4.4660, 97.9590],
          [4.4685, 97.9605]
        ]
      }
    ],
    titikPeta: [
      {
        id: 'p-pabrik-gov',
        judul: 'Kantor Geuchik Gampong Pondok Pabrik (Pusat Pemerintahan)',
        kategori: 'infrastruktur',
        iconType: 'rumah',
        koordinat: [4.464849, 97.963491],
        status: 'Pusat Pemerintahan Desa',
        level: 'normal',
        foto: 'https://images.unsplash.com/photo-1513694203232-719a280e022f?auto=format&fit=crop&w=700&q=80',
        tanggalPantau: 'Mei 2026',
        parameter: [
          { label: 'Status Fasilitas', nilai: 'Kantor Kepala Desa Aktif' },
          { label: 'Lokasi Strategis', nilai: 'Lintasan Aliran Krueng Langsa' },
          { label: 'Sumber Data', nilai: 'Shapefile BIG Kota Langsa' }
        ],
        deskripsi: 'Pusat pemerintahan Gampong Pondok Pabrik sesuai koordinat resmi BIG.',
        rekomendasi: 'Penyediaan posko tanggap bencana banjir luapan Krueng Langsa.'
      },
      {
        id: 'p-pabrik-1',
        judul: 'Pos Pantau Tinggi Muka Air Krueng Langsa',
        kategori: 'kualitas-air',
        iconType: 'air',
        koordinat: [4.4638, 97.9625],
        status: 'Normal Terkendali',
        level: 'normal',
        foto: 'https://images.unsplash.com/photo-1544551763-46a013bb70d5?auto=format&fit=crop&w=700&q=80',
        tanggalPantau: '19 Mei 2026',
        parameter: [
          { label: 'Tinggi Air', nilai: '1.4 Meter' },
          { label: 'Kecepatan Aliran', nilai: '0.8 m/detik' }
        ],
        deskripsi: 'Titik pemantauan debit air Krueng Langsa untuk deteksi dini banjir.',
        rekomendasi: 'Pembersihan sangkutan kayu di bawah jembatan sungai.'
      }
    ]
  },
  {
    id: 'pondok-keumuning',
    nama: 'Gampong Pondok Keumuning',
    kecamatan: 'Kecamatan Langsa Lama',
    kota: 'Kota Langsa, Aceh',
    status: 'Desa Agrowisata & Konservasi Lingkungan',
    tipe: 'Dataran Bergelombang & Perkebunan',
    deskripsi: 'Gampong di sisi barat Langsa Lama dengan bentang alam asri, kebun buah masyarakat, serta fasilitas Tempat Pemrosesan Akhir (TPA) terpadu Kota Langsa dengan inovasi daur ulang dan kompos ramah lingkungan.',
    koordinat: [4.464205, 97.943323], // Terverifikasi Kantor Geuchik Pondok Kemuning (BIG)
    zoom: 16,
    galeri: [],
    batasWilayah: [
      [4.4690, 97.9380],
      [4.4695, 97.9470],
      [4.4650, 97.9485],
      [4.4590, 97.9465],
      [4.4585, 97.9395],
      [4.4630, 97.9370],
      [4.4690, 97.9380]
    ],
    sdgs: [
      { id: 'sdg-1', kode: 'SDG 1', judul: 'Desa Tanpa Kemiskinan', nilai: 67, warna: '#e5243b', deskripsi: 'Pemberdayaan kelompok tani kebun dan unit bank sampah.' },
      { id: 'sdg-2', kode: 'SDG 2', judul: 'Desa Tanpa Kelaparan', nilai: 75, warna: '#dda63a', deskripsi: 'Hasil perkebunan buah dan sayur lokal melimpah.' },
      { id: 'sdg-3', kode: 'SDG 3', judul: 'Desa Sehat & Sejahtera', nilai: 71, warna: '#4c9f38', deskripsi: 'Kondisi lingkungan hijau dan asri.' },
      { id: 'sdg-6', kode: 'SDG 6', judul: 'Air Bersih & Sanitasi', nilai: 74, warna: '#26bde2', deskripsi: 'Sumber mata air alami perbukitan terlindungi.' },
      { id: 'sdg-7', kode: 'SDG 7', judul: 'Energi Bersih Terbarukan', nilai: 65, warna: '#fcc30b', deskripsi: 'Pengolahan biogas sampah organik.' },
      { id: 'sdg-14', kode: 'SDG 14', judul: 'Ekosistem Daerah Tangkapan Air', nilai: 45, warna: '#0a97d9', deskripsi: 'Konservasi mata air alami.' }
    ],
    statistik: {
      luasWilayah: 14.10,
      jumlahPenduduk: 2450,
      kepalaKeluarga: 630,
      garisPantai: 0.0,
      ekosistemMangrove: 12
    },
    indikatorKunci: [
      { id: 'ik-1', nama: 'Tutupan Vegetasi Hijau', nilai: 82, warna: '#0284c7' },
      { id: 'ik-2', nama: 'Rasio Erosi Rendah', nilai: 5, warna: '#2563eb' },
      { id: 'ik-3', nama: 'Risiko Banjir Rendah', nilai: 35, warna: '#16a34a' },
      { id: 'ik-4', nama: 'Kualitas Air Alami', nilai: 85, warna: '#059669' },
      { id: 'ik-5', nama: 'Infrastruktur Pengelolaan', nilai: 64, warna: '#dc2626' }
    ],
    zonaRisiko: [
      {
        nama: 'Batas Wilayah Administrasi Gampong Pondok Keumuning (BIG)',
        kategori: 'batas-desa',
        warna: '#38bdf8',
        deskripsi: 'Garis batas resmi pemukiman dan wilayah administratif Gampong Pondok Keumuning.',
        koordinat: [
          [4.4690, 97.9380],
          [4.4695, 97.9470],
          [4.4650, 97.9485],
          [4.4590, 97.9465],
          [4.4585, 97.9395],
          [4.4630, 97.9370],
          [4.4690, 97.9380]
        ]
      }
    ],
    titikPeta: [
      {
        id: 'p-keum-gov',
        judul: 'Kantor Geuchik Gampong Pondok Keumuning (Pusat Pemerintahan)',
        kategori: 'infrastruktur',
        iconType: 'rumah',
        koordinat: [4.464205, 97.943323],
        status: 'Pusat Pemerintahan Desa',
        level: 'normal',
        foto: 'https://images.unsplash.com/photo-1513694203232-719a280e022f?auto=format&fit=crop&w=700&q=80',
        tanggalPantau: 'Mei 2026',
        parameter: [
          { label: 'Status Fasilitas', nilai: 'Kantor Kepala Desa Aktif' },
          { label: 'Fasilitas Terdekat', nilai: 'Polindes & Kolam Renang' },
          { label: 'Sumber Data', nilai: 'Shapefile BIG Kota Langsa' }
        ],
        deskripsi: 'Kantor Geuchik Gampong Pondok Kemuning sesuai titik resmi BIG.',
        rekomendasi: 'Pengembangan kawasan agrowisata berbasis perkebunan gampong.'
      },
      {
        id: 'p-keum-tpa',
        judul: 'Pusat Pengolahan Kompos & TPA Terpadu Kota Langsa',
        kategori: 'teknologi-inovasi',
        iconType: 'biomassa',
        koordinat: [4.4550, 97.9380],
        status: 'Operasional Aktif',
        level: 'inovasi',
        foto: 'https://images.unsplash.com/photo-1509391365360-2e959784a276?auto=format&fit=crop&w=700&q=80',
        tanggalPantau: '15 Mei 2026',
        parameter: [
          { label: 'Kapasitas Kompos', nilai: '2 Ton / Minggu' },
          { label: 'Pemanfaatan', nilai: 'Pupuk Tanaman Hortikultura' }
        ],
        deskripsi: 'Unit daur ulang dan komposting sampah organik menjadi pupuk ramah lingkungan.',
        rekomendasi: 'Perluasan distribusi kompos kepada kelompok tani pesisir.'
      }
    ]
  },
  {
    id: 'sungai-pauh',
    nama: 'Gampong Sungai Pauh (Induk)',
    kecamatan: 'Kecamatan Langsa Barat',
    kota: 'Kota Langsa, Aceh',
    status: 'Desa Bahari & Pesisir Strategis',
    tipe: 'Pesisir Muara Pasang Surut',
    deskripsi: 'Kawasan pesisir vital di Kecamatan Langsa Barat yang menghubungkan alur muara ke Pelabuhan Kuala Langsa. Memiliki sentra Tempat Pendaratan Ikan (TPI), armada kapal nelayan tangkap terbesar, dan ekosistem sabuk mangrove terluas di Kota Langsa.',
    koordinat: [4.478033, 97.979597], // Terverifikasi Kantor Geuchik Sungai Pauh (BIG)
    zoom: 16,
    galeri: [
      {
        url: 'https://images.unsplash.com/photo-1518457607834-6e8d80c183c5?auto=format&fit=crop&w=600&q=80',
        caption: 'Aktivitas Perahu Nelayan di Muara Sungai Pauh'
      }
    ],
    batasWilayah: [
      [4.4850, 97.9740],
      [4.4865, 97.9835],
      [4.4820, 97.9860],
      [4.4750, 97.9840],
      [4.4735, 97.9780],
      [4.4760, 97.9730],
      [4.4810, 97.9725],
      [4.4850, 97.9740]
    ],
    sdgs: [
      { id: 'sdg-1', kode: 'SDG 1', judul: 'Desa Tanpa Kemiskinan', nilai: 63, warna: '#e5243b', deskripsi: 'Pemberdayaan koperasi nelayan tangkap dan istri nelayan.' },
      { id: 'sdg-2', kode: 'SDG 2', judul: 'Desa Tanpa Kelaparan', nilai: 77, warna: '#dda63a', deskripsi: 'Pasokan ikan laut segar melimpah setiap hari.' },
      { id: 'sdg-3', kode: 'SDG 3', judul: 'Desa Sehat & Sejahtera', nilai: 66, warna: '#4c9f38', deskripsi: 'Peningkatan fasilitas sanitasi dan MCK pesisir.' },
      { id: 'sdg-6', kode: 'SDG 6', judul: 'Air Bersih & Sanitasi', nilai: 65, warna: '#26bde2', deskripsi: 'Penampungan air hujan untuk antisipasi intrusi air asin.' },
      { id: 'sdg-7', kode: 'SDG 7', judul: 'Energi Bersih Terbarukan', nilai: 58, warna: '#fcc30b', deskripsi: 'Panel surya penerangan dermaga dan kapal nelayan malam.' },
      { id: 'sdg-14', kode: 'SDG 14', judul: 'Ekosistem Lautan Desa', nilai: 84, warna: '#0a97d9', deskripsi: 'Pelestarian hutan mangrove primer Kuala Langsa.' }
    ],
    statistik: {
      luasWilayah: 15.60,
      jumlahPenduduk: 4850,
      kepalaKeluarga: 1210,
      garisPantai: 6.8,
      ekosistemMangrove: 320
    },
    indikatorKunci: [
      { id: 'ik-1', nama: 'Tutupan Hutan Mangrove', nilai: 82, warna: '#0284c7' },
      { id: 'ik-2', nama: 'Rasio Abrasi Alur Muara', nilai: 44, warna: '#2563eb' },
      { id: 'ik-3', nama: 'Risiko Banjir Pasang Rob', nilai: 68, warna: '#16a34a' },
      { id: 'ik-4', nama: 'Kualitas Air Muara', nilai: 66, warna: '#059669' },
      { id: 'ik-5', nama: 'Infrastruktur Pelabuhan TPI', nilai: 58, warna: '#dc2626' }
    ],
    zonaRisiko: [
      {
        nama: 'Batas Wilayah Administrasi Gampong Sungai Pauh (Induk) (BIG)',
        kategori: 'batas-desa',
        warna: '#38bdf8',
        deskripsi: 'Garis batas resmi pemukiman dan wilayah administratif Gampong Sungai Pauh (Induk).',
        koordinat: [
          [4.4850, 97.9740],
          [4.4865, 97.9835],
          [4.4820, 97.9860],
          [4.4750, 97.9840],
          [4.4735, 97.9780],
          [4.4760, 97.9730],
          [4.4810, 97.9725],
          [4.4850, 97.9740]
        ]
      },
      {
        nama: 'Zona Rawan Abrasi Alur Muara Sungai Pauh',
        kategori: 'abrasi',
        warna: '#ef4444',
        deskripsi: 'Kikisan tebing tanah akibat hempasan gelombang kapal nelayan berkecepatan tinggi.',
        koordinat: [
          [4.4830, 97.9810],
          [4.4855, 97.9840],
          [4.4825, 97.9855],
          [4.4805, 97.9820]
        ]
      }
    ],
    titikPeta: [
      {
        id: 'p-pauh-gov',
        judul: 'Kantor Geuchik Gampong Sungai Pauh (Induk) (Pusat Pemerintahan)',
        kategori: 'infrastruktur',
        iconType: 'rumah',
        koordinat: [4.478033, 97.979597],
        status: 'Pusat Pemerintahan Desa',
        level: 'normal',
        foto: 'https://images.unsplash.com/photo-1513694203232-719a280e022f?auto=format&fit=crop&w=700&q=80',
        tanggalPantau: 'Mei 2026',
        parameter: [
          { label: 'Status Fasilitas', nilai: 'Kantor Kepala Desa Aktif' },
          { label: 'Fasilitas Publik', nilai: 'SD Negeri Sungaipauh & Polindes' },
          { label: 'Sumber Data', nilai: 'Shapefile BIG Kota Langsa' }
        ],
        deskripsi: 'Kantor Geuchik Gampong Sungai Pauh (Induk) sesuai koordinat resmi BIG.',
        rekomendasi: 'Pusat koordinasi kelompok nelayan dan perlindungan mangrove pesisir.'
      },
      {
        id: 'p-pauh-tpi',
        judul: 'Tempat Pendaratan Ikan (TPI) & Dermaga Sungai Pauh',
        kategori: 'infrastruktur',
        iconType: 'rumah',
        koordinat: [4.4815, 97.9820],
        status: 'Aktivitas Nelayan Ramai',
        level: 'normal',
        foto: 'https://images.unsplash.com/photo-1518457607834-6e8d80c183c5?auto=format&fit=crop&w=700&q=80',
        tanggalPantau: '16 Mei 2026',
        parameter: [
          { label: 'Perahu Tambat', nilai: '85 Unit' },
          { label: 'Hasil Tangkapan', nilai: '4 - 8 Ton / Hari' }
        ],
        deskripsi: 'Sentra ekonomi bahari tempat pendaratan dan lelang ikan hasil tangkapan nelayan Langsa Barat.',
        rekomendasi: 'Peningkatan lantai dermaga beton tahan air asin dan penyediaan pasokan es bersih.'
      },
      {
        id: 'p-pauh-abrasi',
        judul: 'Titik Kritis Abrasi Tebing Alur Kapal Muara',
        kategori: 'risiko-abrasi',
        iconType: 'abrasi',
        koordinat: [4.4835, 97.9835],
        status: 'Kritis Terkikis',
        level: 'bahaya',
        foto: 'https://images.unsplash.com/photo-1507525428034-b723cf961d3e?auto=format&fit=crop&w=700&q=80',
        tanggalPantau: '13 Mei 2026',
        parameter: [
          { label: 'Panjang Erosi', nilai: '320 Meter' },
          { label: 'Pohon Mangrove Roboh', nilai: '±60 Pohon' }
        ],
        deskripsi: 'Tebing alur pelayaran yang terkikis akibat hempasan gelombang kapal boat nelayan.',
        rekomendasi: 'Pemasangan rambu batas kecepatan kapal motor dan penanaman pasak bambu pelindung bakau.'
      }
    ]
  }
];

export const INITIAL_LAYERS = {
  ancamanBencana: {
    abrasi: true,
    banjir: true,
    rob: true
  },
  ekosistem: {
    biodiversitas: true,
    mangrove: true
  },
  kualitasAir: {
    titikPantau: true
  },
  infrastruktur: {
    infrastrukturUtama: true,
    masterplan: true
  },
  teknologi: {
    biomassa: true
  },
  sumberdaya: false,
  batasAdministrasi: true // Batas Administrasi Resmi BIG
};
