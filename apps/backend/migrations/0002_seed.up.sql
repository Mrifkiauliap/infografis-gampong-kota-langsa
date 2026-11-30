-- 0002_seed.up.sql
-- Seed awal RBAC (permissions, roles, role_permissions), kecamatan Kota Langsa, SDGs, lapisan peta, & data sampel pengujian

INSERT IGNORE INTO permissions (code, name, group_name, description) VALUES
('map:read', 'Lihat Peta & Data Gampong', 'Peta & Gampong', 'Mengakses peta interaktif, lapisan peta, profil gampong aktif, statistik, SDGs, indikator, dan galeri'),
('gampong:read_draft', 'Lihat Gampong Draft', 'Peta & Gampong', 'Melihat gampong yang masih berstatus draft'),
('gampong:write', 'Kelola Data Gampong', 'Peta & Gampong', 'Menambah dan mengubah profil gampong, statistik, skor SDGs, indikator kunci, serta galeri media'),
('gampong:delete', 'Hapus Gampong', 'Peta & Gampong', 'Menghapus data master gampong'),
('layers:manage', 'Kelola Lapisan Peta', 'Lapisan Peta', 'Menambah, mengubah, mengurutkan, dan menghapus konfigurasi lapisan peta'),
('features:write', 'Kelola Fitur Peta', 'Lapisan Peta', 'Menambah, mengubah, dan menghapus titik atau poligon pada lapisan peta'),
('imports:run', 'Import Dataset Massal', 'Import Data', 'Menjalankan import CSV/XLSX/GeoJSON dan melihat riwayat import'),
('users:manage', 'Kelola Pengguna', 'Pengguna & RBAC', 'Menambah, mengubah, menonaktifkan, reset password, dan menetapkan role pengguna'),
('roles:manage', 'Kelola Peran & Hak Akses', 'Pengguna & RBAC', 'Menambah, mengubah, menghapus role serta mengatur daftar permission milik role');

INSERT IGNORE INTO roles (slug, name, description, is_system) VALUES
('admin', 'Super Admin', 'Akses penuh seluruh sistem termasuk manajemen pengguna, peran, dan hak akses', 1),
('operator', 'Operator Data', 'Mengelola data gampong, statistik, fitur peta, dan import dataset', 0),
('viewer', 'Viewer', 'Akses baca peta interaktif dan profil gampong aktif', 0);

-- Role admin: semua permission
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.slug = 'admin';

-- Role operator: read + write gampong, features, import
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN ('map:read', 'gampong:read_draft', 'gampong:write', 'features:write', 'imports:run')
WHERE r.slug = 'operator';

-- Role viewer: read-only
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN ('map:read')
WHERE r.slug = 'viewer';

-- 5 Kecamatan Kota Langsa (Kode Kemendagri 11.74)
INSERT IGNORE INTO kecamatan (kode_kecamatan, nama) VALUES
('117401', 'Langsa Timur'),
('117402', 'Langsa Barat'),
('117403', 'Langsa Kota'),
('117404', 'Langsa Lama'),
('117405', 'Langsa Baro');

-- Master SDGs Desa awal (mengacu pada referensi tampilan)
INSERT IGNORE INTO sdg_goals (code, title, icon_key, color_hex, sort_order) VALUES
('SDG-01', 'No Poverty', 'sdg-1', '#E5243B', 1),
('SDG-02', 'Zero Hunger', 'sdg-2', '#DDA63A', 2),
('SDG-03', 'Good Health & Well-being', 'sdg-3', '#4C9F38', 3),
('SDG-06', 'Clean Water & Sanitation', 'sdg-6', '#26BDE2', 4),
('SDG-08', 'Decent Work & Economic Growth', 'sdg-8', '#A21942', 5),
('SDG-14', 'Life Below Water', 'sdg-14', '#0A97D9', 6);

-- Kategori Lapisan Peta
INSERT IGNORE INTO map_layer_categories (slug, nama, sort_order) VALUES
('ancaman-bencana', 'Ancaman Bencana (Risiko)', 1),
('keanekaragaman-ekosistem', 'Keanekaragaman & Ekosistem', 2),
('kualitas-air', 'Kualitas Air', 3),
('infrastruktur-perencanaan', 'Infrastruktur & Perencanaan', 4),
('teknologi-inovasi', 'Teknologi & Inovasi', 5);

-- Lapisan Peta Tematik awal
INSERT IGNORE INTO map_layers (category_id, slug, nama, geometry_type, color_hex, icon_key, default_visible, sort_order, is_active)
SELECT c.id, v.slug, v.nama, v.geometry_type, v.color_hex, v.icon_key, v.default_visible, v.sort_order, 1
FROM (
    SELECT 'ancaman-bencana' AS cat_slug, 'risiko-abrasi' AS slug, 'Risiko Abrasi' AS nama, 'polygon' AS geometry_type, '#DC2626' AS color_hex, 'wave-warning' AS icon_key, 1 AS default_visible, 1 AS sort_order
    UNION ALL SELECT 'ancaman-bencana', 'risiko-banjir', 'Risiko Banjir', 'polygon', '#EF4444', 'flood', 1, 2
    UNION ALL SELECT 'ancaman-bencana', 'risiko-rob', 'Risiko Rob/Pasang Air Laut', 'polygon', '#B91C1C', 'tide', 1, 3
    UNION ALL SELECT 'keanekaragaman-ekosistem', 'biodiversitas', 'Biodiversitas', 'polygon', '#22C55E', 'leaf', 1, 1
    UNION ALL SELECT 'keanekaragaman-ekosistem', 'mangrove', 'Mangrove', 'polygon', '#15803D', 'mangrove', 1, 2
    UNION ALL SELECT 'kualitas-air', 'titik-pantau-kualitas-air', 'Titik Pantau Kualitas Air', 'point', '#2563EB', 'water-drop', 1, 1
    UNION ALL SELECT 'infrastruktur-perencanaan', 'infrastruktur', 'Infrastruktur', 'point', '#EA580C', 'building', 1, 1
    UNION ALL SELECT 'infrastruktur-perencanaan', 'rencana-tata-ruang', 'Rencana Tata Ruang (Masterplan)', 'polygon', '#F97316', 'map-plan', 0, 2
    UNION ALL SELECT 'teknologi-inovasi', 'prototipe-teknologi-biomassa', 'Prototipe Teknologi Biomassa', 'point', '#EAB308', 'bolt-leaf', 1, 1
) v
JOIN map_layer_categories c ON c.slug = v.cat_slug;

-- Sampel Gampong Kota Langsa (4 active + 1 draft untuk uji RBAC gampong:read_draft)
INSERT IGNORE INTO gampong (kecamatan_id, kode_gampong, slug, nama, kategori, deskripsi, center_lat, center_lng, boundary_geojson, status)
SELECT k.id, v.kode_gampong, v.slug, v.nama, v.kategori, v.deskripsi, v.center_lat, v.center_lng, v.boundary_geojson, v.status
FROM (
    SELECT '117402' AS kec_kode, '1174022001' AS kode_gampong, 'gampong-sidodadi' AS slug, 'Gampong Sidodadi' AS nama, 'Desa Pesisir' AS kategori,
           'Desa pesisir dengan ekosistem mangrove penting, berpotensi besar dalam konservasi, perikanan berkelanjutan, dan inovasi biomassa.' AS deskripsi,
           4.4689000 AS center_lat, 97.9637000 AS center_lng,
           '{"type":"Polygon","coordinates":[[[97.9540,4.4620],[97.9720,4.4620],[97.9720,4.4760],[97.9540,4.4760],[97.9540,4.4620]]]}' AS boundary_geojson,
           'active' AS status
    UNION ALL
    SELECT '117402', '1174022002', 'gampong-kuala-langsa', 'Gampong Kuala Langsa', 'Desa Pesisir',
           'Kawasan pelabuhan dan ekowisata hutan mangrove utama di pesisir utara Kota Langsa.',
           4.5210000, 97.9825000,
           '{"type":"Polygon","coordinates":[[[97.9710,4.5130],[97.9940,4.5130],[97.9940,4.5290],[97.9710,4.5290],[97.9710,4.5130]]]}',
           'active'
    UNION ALL
    SELECT '117405', '1174052001', 'gampong-alue-dua', 'Gampong Alue Dua', 'Desa Perkotaan',
           'Wilayah penyangga permukiman dan area resapan drainase di Kecamatan Langsa Baro.',
           4.4762000, 97.9384000,
           '{"type":"Polygon","coordinates":[[[97.9290,4.4690],[97.9480,4.4690],[97.9480,4.4830],[97.9290,4.4830],[97.9290,4.4690]]]}',
           'active'
    UNION ALL
    SELECT '117403', '1174032001', 'gampong-blang-seunibong', 'Gampong Blang Seunibong', 'Desa Kota',
           'Gampong pusat layanan perdagangan dan infrastruktur perkotaan di Kecamatan Langsa Kota.',
           4.4725000, 97.9688000,
           '{"type":"Polygon","coordinates":[[[97.9620,4.4670],[97.9760,4.4670],[97.9760,4.4780],[97.9620,4.4780],[97.9620,4.4670]]]}',
           'active'
    UNION ALL
    SELECT '117401', '1174012001', 'gampong-simpang-lhee', 'Gampong Simpang Lhee', 'Desa Pesisir',
           'Data awal hasil survei lapangan yang masih menunggu verifikasi akhir (draft).',
           4.4910000, 98.0120000,
           '{"type":"Polygon","coordinates":[[[98.0030,4.4840],[98.0210,4.4840],[98.0210,4.4980],[98.0030,4.4980],[98.0030,4.4840]]]}',
           'draft'
) v
JOIN kecamatan k ON k.kode_kecamatan = v.kec_kode;

-- Sampel Statistik Utama (2024 & 2023)
INSERT IGNORE INTO gampong_statistics (gampong_id, tahun, luas_wilayah_km2, jumlah_penduduk, kepala_keluarga, garis_pantai_km, ekosistem_mangrove_ha, sumber_data)
SELECT g.id, v.tahun, v.luas, v.penduduk, v.kk, v.pantai, v.mangrove, v.sumber
FROM (
    SELECT 'gampong-sidodadi' AS slug, 2024 AS tahun, 12.45 AS luas, 3246 AS penduduk, 812 AS kk, 4.70 AS pantai, 186.00 AS mangrove, 'Pemkab Langsa / BPS 2024' AS sumber
    UNION ALL SELECT 'gampong-sidodadi', 2023, 12.45, 3180, 795, 4.75, 181.50, 'Pemkab Langsa / BPS 2023'
    UNION ALL SELECT 'gampong-kuala-langsa', 2024, 18.20, 4120, 1035, 6.40, 310.00, 'Pemkab Langsa / BPS 2024'
    UNION ALL SELECT 'gampong-alue-dua', 2024, 7.80, 5410, 1360, 0.00, 0.00, 'Pemkab Langsa / BPS 2024'
    UNION ALL SELECT 'gampong-blang-seunibong', 2024, 2.35, 3890, 970, 0.00, 0.00, 'Pemkab Langsa / BPS 2024'
) v
JOIN gampong g ON g.slug = v.slug;

-- Sampel Skor SDGs Desa (2024)
INSERT IGNORE INTO gampong_sdg_scores (gampong_id, sdg_goal_id, tahun, score, notes)
SELECT g.id, sg.id, 2024, v.score, v.notes
FROM (
    SELECT 'gampong-sidodadi' AS g_slug, 'SDG-01' AS sdg_code, 66.00 AS score, 'Program penguatan ekonomi nelayan pesisir' AS notes
    UNION ALL SELECT 'gampong-sidodadi', 'SDG-02', 72.00, 'Ketahanan pangan hasil perikanan tambak'
    UNION ALL SELECT 'gampong-sidodadi', 'SDG-03', 68.00, 'Akses puskesmas pembantu dan sanitasi pesisir'
    UNION ALL SELECT 'gampong-sidodadi', 'SDG-06', 75.00, 'Cakupan air bersih dan titik pantau kualitas air'
    UNION ALL SELECT 'gampong-sidodadi', 'SDG-08', 61.00, 'Pengembangan UMKM olahan hasil laut dan biomassa'
    UNION ALL SELECT 'gampong-sidodadi', 'SDG-14', 78.00, 'Konservasi ekosistem mangrove dan terumbu pesisir'
    UNION ALL SELECT 'gampong-kuala-langsa', 'SDG-01', 69.00, 'Penguatan ekonomi ekowisata mangrove'
    UNION ALL SELECT 'gampong-kuala-langsa', 'SDG-06', 71.00, 'Akses air bersih kawasan pelabuhan'
    UNION ALL SELECT 'gampong-kuala-langsa', 'SDG-14', 82.00, 'Kawasan konservasi mangrove utama Kota Langsa'
) v
JOIN gampong g ON g.slug = v.g_slug
JOIN sdg_goals sg ON sg.code = v.sdg_code;

-- Sampel Indikator Kunci (2024)
INSERT IGNORE INTO gampong_indicators (gampong_id, tahun, code, label, value_numeric, unit, color_key, sort_order)
SELECT g.id, 2024, v.code, v.label, v.val, '%', v.color_key, v.sort_order
FROM (
    SELECT 'gampong-sidodadi' AS g_slug, 'tutupan_mangrove' AS code, 'Tutupan Mangrove' AS label, 72.00 AS val, 'blue' AS color_key, 1 AS sort_order
    UNION ALL SELECT 'gampong-sidodadi', 'risiko_abrasi_tinggi', 'Risiko Abrasi Tinggi', 38.00, 'blue', 2
    UNION ALL SELECT 'gampong-sidodadi', 'risiko_banjir_sedang', 'Risiko Banjir Sedang', 55.00, 'green', 3
    UNION ALL SELECT 'gampong-sidodadi', 'kualitas_air_baik', 'Kualitas Air Baik', 68.00, 'green', 4
    UNION ALL SELECT 'gampong-sidodadi', 'infrastruktur_prioritas', 'Infrastruktur Prioritas', 60.00, 'red', 5
    UNION ALL SELECT 'gampong-kuala-langsa', 'tutupan_mangrove', 'Tutupan Mangrove', 84.00, 'green', 1
    UNION ALL SELECT 'gampong-kuala-langsa', 'risiko_rob_sedang', 'Risiko Rob Pasang', 46.00, 'amber', 2
    UNION ALL SELECT 'gampong-kuala-langsa', 'kualitas_air_baik', 'Kualitas Air Baik', 73.00, 'blue', 3
) v
JOIN gampong g ON g.slug = v.g_slug;

-- Sampel Fitur Peta (GeoJSON Polygon & Point per Lapisan Peta)
INSERT INTO map_features (layer_id, gampong_id, nama, deskripsi, geometry_type, latitude, longitude, geojson_geometry, properties_json, recorded_at)
SELECT l.id, g.id, v.nama, v.deskripsi, v.geom_type, v.lat, v.lng, v.geojson, v.props, v.recorded_at
FROM (
    SELECT 'risiko-abrasi' AS layer_slug, 'gampong-sidodadi' AS g_slug, 'Zona Abrasi Pesisir Sidodadi' AS nama,
           'Garis pantai dengan tingkat abrasi tinggi yang memerlukan pemecah gelombang dan rehabilitasi mangrove.' AS deskripsi,
           'Polygon' AS geom_type, NULL AS lat, NULL AS lng,
           '{"type":"Polygon","coordinates":[[[97.9550,4.4640],[97.9630,4.4640],[97.9630,4.4710],[97.9550,4.4710],[97.9550,4.4640]]]}' AS geojson,
           '{"tingkat_risiko":"Tinggi","skor":38}' AS props, '2024-05-24' AS recorded_at
    UNION ALL
    SELECT 'risiko-banjir', 'gampong-alue-dua', 'Zona Genangan Alue Dua',
           'Area rawan genangan musiman saat curah hujan tinggi.',
           'Polygon', NULL, NULL,
           '{"type":"Polygon","coordinates":[[[97.9320,4.4710],[97.9430,4.4710],[97.9430,4.4790],[97.9320,4.4790],[97.9320,4.4710]]]}',
           '{"tingkat_risiko":"Sedang","skor":55}', '2024-05-24'
    UNION ALL
    SELECT 'mangrove', 'gampong-sidodadi', 'Sabuk Hijau Mangrove Sidodadi',
           'Kawasan konservasi mangrove aktif seluas 186 ha.',
           'Polygon', NULL, NULL,
           '{"type":"Polygon","coordinates":[[[97.9600,4.4660],[97.9700,4.4660],[97.9700,4.4740],[97.9600,4.4740],[97.9600,4.4660]]]}',
           '{"luas_ha":186,"tutupan_persen":72}', '2024-05-24'
    UNION ALL
    SELECT 'titik-pantau-kualitas-air', 'gampong-sidodadi', 'Stasiun Pantau Muara Sidodadi',
           'Pemantauan salinitas, pH, dan kekeruhan air muara.',
           'Point', 4.4711000, 97.9612000,
           '{"type":"Point","coordinates":[97.9612,4.4711]}',
           '{"ph":7.4,"salinitas_ppt":28.5,"status":"Baik"}', '2024-05-20'
    UNION ALL
    SELECT 'titik-pantau-kualitas-air', 'gampong-kuala-langsa', 'Stasiun Pantau Kuala Langsa',
           'Pemantauan kualitas air estuari dan alur pelabuhan.',
           'Point', 4.5205000, 97.9810000,
           '{"type":"Point","coordinates":[97.9810,4.5205]}',
           '{"ph":7.6,"salinitas_ppt":30.1,"status":"Baik"}', '2024-05-20'
    UNION ALL
    SELECT 'infrastruktur', 'gampong-sidodadi', 'Tanggul Penahan Ombak Sidodadi',
           'Infrastruktur prioritas pelindung garis pantai sepanjang 1.2 km.',
           'Point', 4.4665000, 97.9595000,
           '{"type":"Point","coordinates":[97.9595,4.4665]}',
           '{"jenis":"Tanggul Pesisir","kondisi":"Baik"}', '2024-05-18'
    UNION ALL
    SELECT 'prototipe-teknologi-biomassa', 'gampong-sidodadi', 'Prototipe Reaktor Biomassa Pesisir',
           'Inovasi pemanfaatan limbah serasah mangrove dan biomassa lokal oleh FST Universitas Samudra.',
           'Point', 4.4702000, 97.9675000,
           '{"type":"Point","coordinates":[97.9675,4.4702]}',
           '{"kapasitas_kg_hari":150,"status":"Operasional"}', '2024-05-22'
) v
JOIN map_layers l ON l.slug = v.layer_slug
LEFT JOIN gampong g ON g.slug = v.g_slug
WHERE NOT EXISTS (
    SELECT 1 FROM map_features mf WHERE mf.layer_id = l.id AND mf.nama = v.nama
);
