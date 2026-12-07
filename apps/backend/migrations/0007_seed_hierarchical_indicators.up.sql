-- 0007_seed_hierarchical_indicators.up.sql
-- Seed struktur kategori berhierarki (induk & sub-kategori), template atribut custom indikator,
-- 4 indikator custom baru (polygon, line, pinpoint), serta 5 fitur contoh di Kota Langsa.

-- 1. Perbarui ikon & deskripsi kategori induk yang sudah ada
UPDATE map_layer_categories SET icon_key = 'shield-alert', description = 'Pemetaan zona bahaya abrasi, banjir, genangan, dan pasang rob di 5 gampong sasaran' WHERE slug = 'ancaman-bencana';
UPDATE map_layer_categories SET icon_key = 'trees', description = 'Kawasan konservasi mangrove, ruang terbuka hijau, keanekaragaman hayati, dan pertanian' WHERE slug = 'keanekaragaman-ekosistem';
UPDATE map_layer_categories SET icon_key = 'droplets', description = 'Pemantauan kualitas air baku, sumur dangkal, dan kedalaman saluran' WHERE slug = 'kualitas-air';
UPDATE map_layer_categories SET icon_key = 'building-2', description = 'Jaringan jalan, saluran drainase, tata ruang, serta fasilitas pelayanan warga' WHERE slug = 'infrastruktur-perencanaan';
UPDATE map_layer_categories SET icon_key = 'cpu', description = 'Penerapan teknologi tepat guna, biomassa, dan sistem informasi gampong' WHERE slug = 'teknologi-inovasi';
UPDATE map_layer_categories SET icon_key = 'life-buoy', description = 'Lokasi titik kumpul evakuasi (Sidodadi) dan koridor jalur penyelamatan' WHERE slug = 'evakuasi-titik-kumpul';
UPDATE map_layer_categories SET icon_key = 'map', description = 'Lapisan vektor dasar resmi Badan Informasi Geospasial skala 1:50.000' WHERE slug = 'referensi-big';

-- 2. Tambahkan 4 sub-kategori berhierarki (aman dari MySQL Error 1093 lewat derived table)
INSERT IGNORE INTO map_layer_categories (parent_id, slug, nama, icon_key, description, sort_order)
SELECT p.id, 'hidrometeorologi-pesisir', 'Hidrometeorologi & Pesisir', 'waves', 'Risiko banjir, abrasi pantai, dan genangan rob', 1
FROM (SELECT id FROM map_layer_categories WHERE slug = 'ancaman-bencana' LIMIT 1) p;

INSERT IGNORE INTO map_layer_categories (parent_id, slug, nama, icon_key, description, sort_order)
SELECT p.id, 'ekosistem-pesisir-mangrove', 'Ekosistem Pesisir & Mangrove', 'trees', 'Tutupan mangrove, biodiversitas, dan lahan produktif', 1
FROM (SELECT id FROM map_layer_categories WHERE slug = 'keanekaragaman-ekosistem' LIMIT 1) p;

INSERT IGNORE INTO map_layer_categories (parent_id, slug, nama, icon_key, description, sort_order)
SELECT p.id, 'jaringan-akses-drainase', 'Jaringan Jalan & Drainase', 'route', 'Garis koridor jalan evakuasi dan saluran drainase primer', 1
FROM (SELECT id FROM map_layer_categories WHERE slug = 'infrastruktur-perencanaan' LIMIT 1) p;

INSERT IGNORE INTO map_layer_categories (parent_id, slug, nama, icon_key, description, sort_order)
SELECT p.id, 'fasilitas-layanan-publik', 'Fasilitas & Layanan Publik', 'landmark', 'Titik fasilitas pendidikan, kesehatan, dan kantor pelayanan warga', 2
FROM (SELECT id FROM map_layer_categories WHERE slug = 'infrastruktur-perencanaan' LIMIT 1) p;

-- 3. Pindahkan layer terkait ke sub-kategori hierarki & lengkapi metadata template atribut custom
UPDATE map_layers
SET category_id = COALESCE((SELECT id FROM (SELECT id FROM map_layer_categories WHERE slug = 'hidrometeorologi-pesisir' LIMIT 1) t), category_id),
    description = 'Zona atau kotak area pengamatan abrasi garis pantai dan tebing sungai.',
    default_attributes_json = '[{"key":"tingkat_abrasi","label":"Tingkat Abrasi","unit":"","type":"text"},{"key":"kedalaman_cm","label":"Kedalaman Gerusan","unit":"cm","type":"number"},{"key":"periode_bulan","label":"Periode Pemantauan","unit":"","type":"text"}]'
WHERE slug = 'risiko-abrasi';

UPDATE map_layers
SET category_id = COALESCE((SELECT id FROM (SELECT id FROM map_layer_categories WHERE slug = 'hidrometeorologi-pesisir' LIMIT 1) t), category_id),
    geometry_type = 'mixed',
    description = 'Pemetaan poligon maupun titik pantau kedalaman genangan banjir.',
    default_attributes_json = '[{"key":"kedalaman_cm","label":"Kedalaman Genangan","unit":"cm","type":"number"},{"key":"level_bahaya","label":"Level Bahaya","unit":"","type":"text"},{"key":"durasi_jam","label":"Durasi Genangan","unit":"jam","type":"number"}]'
WHERE slug = 'risiko-banjir';

UPDATE map_layers
SET category_id = COALESCE((SELECT id FROM (SELECT id FROM map_layer_categories WHERE slug = 'hidrometeorologi-pesisir' LIMIT 1) t), category_id),
    description = 'Area paparan pasang surut air laut (rob) di permukiman pesisir.',
    default_attributes_json = '[{"key":"tinggi_rob_cm","label":"Tinggi Pasang Rob","unit":"cm","type":"number"},{"key":"level_bahaya","label":"Level Bahaya","unit":"","type":"text"}]'
WHERE slug = 'risiko-rob';

UPDATE map_layers
SET category_id = COALESCE((SELECT id FROM (SELECT id FROM map_layer_categories WHERE slug = 'ekosistem-pesisir-mangrove' LIMIT 1) t), category_id),
    description = 'Poligon hamparan sabuk hijau dan rehabilitasi hutan mangrove.',
    default_attributes_json = '[{"key":"luas_ha","label":"Luas Area","unit":"ha","type":"number"},{"key":"kerapatan_persen","label":"Kerapatan Kanopi","unit":"%","type":"number"},{"key":"jenis_dominan","label":"Spesies Dominan","unit":"","type":"text"}]'
WHERE slug = 'mangrove';

UPDATE map_layers
SET category_id = COALESCE((SELECT id FROM (SELECT id FROM map_layer_categories WHERE slug = 'ekosistem-pesisir-mangrove' LIMIT 1) t), category_id),
    description = 'Zona keanekaragaman flora, fauna pesisir, dan habitat penyangga.',
    default_attributes_json = '[{"key":"indeks_keanekaragaman","label":"Indeks Keanekaragaman","unit":"","type":"text"},{"key":"spesies_kunci","label":"Spesies Kunci","unit":"","type":"text"}]'
WHERE slug = 'biodiversitas';

UPDATE map_layers
SET description = 'Titik pinpoint pemantauan pH, salinitas, dan kedalaman sumber air.',
    default_attributes_json = '[{"key":"ph","label":"Derajat Keasaman (pH)","unit":"","type":"number"},{"key":"salinitas_ppt","label":"Salinitas","unit":"ppt","type":"number"},{"key":"kedalaman_cm","label":"Kedalaman Air","unit":"cm","type":"number"}]'
WHERE slug = 'titik-pantau-kualitas-air';

UPDATE map_layers
SET category_id = COALESCE((SELECT id FROM (SELECT id FROM map_layer_categories WHERE slug = 'fasilitas-layanan-publik' LIMIT 1) t), category_id),
    description = 'Titik pinpoint infrastruktur umum dan simpul drainase gampong.',
    default_attributes_json = '[{"key":"jenis","label":"Jenis Infrastruktur","unit":"","type":"text"},{"key":"kondisi","label":"Kondisi Fisik","unit":"","type":"text"}]'
WHERE slug = 'infrastruktur';

UPDATE map_layers
SET description = 'Titik lokasi prototipe inovasi teknologi biomassa & energi bersih FST Unsam.',
    default_attributes_json = '[{"key":"kapasitas_kg_hari","label":"Kapasitas Olah","unit":"kg/hari","type":"number"},{"key":"status_operasi","label":"Status Operasi","unit":"","type":"text"}]'
WHERE slug = 'prototipe-teknologi-biomassa';

UPDATE map_layers
SET description = 'Titik pinpoint lokasi kumpul aman evakuasi bencana banjir Kota Langsa.',
    default_attributes_json = '[{"key":"kapasitas_jiwa","label":"Kapasitas Tampung","unit":"jiwa","type":"number"},{"key":"elevasi_m","label":"Elevasi Relatif","unit":"m","type":"number"}]'
WHERE slug = 'titik-kumpul-evakuasi';

-- 4. Tambahkan 4 indikator custom baru (Polygon, Line, dan Pinpoint)
INSERT IGNORE INTO map_layers (category_id, slug, nama, geometry_type, color_hex, icon_key, description, default_attributes_json, default_visible, sort_order, is_active)
SELECT c.id, v.slug, v.nama, v.geometry_type, v.color_hex, v.icon_key, v.description, v.default_attributes_json, v.default_visible, v.sort_order, 1
FROM (
    SELECT 'ekosistem-pesisir-mangrove' AS cat, 'lahan-hijau-pertanian' AS slug, 'Potensi Lahan Hijau & Kebun' AS nama, 'polygon' AS geometry_type, '#84CC16' AS color_hex, 'sprout' AS icon_key,
           'Poligon pemetaan potensi lahan pertanian, perkebunan warga, dan ruang terbuka hijau.' AS description,
           '[{"key":"komoditas","label":"Komoditas Utama","unit":"","type":"text"},{"key":"luas_ha","label":"Luas Lahan","unit":"ha","type":"number"},{"key":"status_lahan","label":"Status Lahan","unit":"","type":"text"}]' AS default_attributes_json,
           1 AS default_visible, 3 AS sort_order
    UNION ALL
    SELECT 'jaringan-akses-drainase', 'jalur-drainase-primer', 'Saluran Drainase Primer', 'line', '#0284C7', 'waves',
           'Garis jaringan saluran drainase utama dan pengendali limpasan antar-gampong.',
           '[{"key":"lebar_m","label":"Lebar Saluran","unit":"m","type":"number"},{"key":"kondisi","label":"Kondisi Saluran","unit":"","type":"text"},{"key":"sedimentasi","label":"Tingkat Sedimentasi","unit":"","type":"text"}]',
           1, 1
    UNION ALL
    SELECT 'jaringan-akses-drainase', 'koridor-jalan-evakuasi', 'Koridor Jalan Evakuasi', 'line', '#0D9488', 'route',
           'Garis rute jalan prioritas penyelamatan warga menuju titik kumpul Gampong Sidodadi.',
           '[{"key":"lebar_jalan_m","label":"Lebar Badan Jalan","unit":"m","type":"number"},{"key":"perkerasan","label":"Jenis Perkerasan","unit":"","type":"text"},{"key":"akses_kendaraan","label":"Akses Kendaraan","unit":"","type":"text"}]',
           1, 2
    UNION ALL
    SELECT 'fasilitas-layanan-publik', 'fasilitas-kesehatan-pendidikan', 'Fasilitas Kesehatan & Pendidikan', 'point', '#7C3AED', 'hospital',
           'Titik pinpoint puskesmas pembantu, posyandu, sekolah, dan balai warga di 5 gampong.',
           '[{"key":"jenis_fasilitas","label":"Jenis Fasilitas","unit":"","type":"text"},{"key":"kapasitas","label":"Kapasitas Layanan","unit":"orang","type":"number"},{"key":"kondisi","label":"Kondisi Bangunan","unit":"","type":"text"}]',
           1, 2
) v
JOIN map_layer_categories c ON c.slug = v.cat;

-- 5. Tambahkan 5 fitur contoh di Kota Langsa (Polygon, Line, dan Pinpoint) secara idempoten
INSERT INTO map_features (layer_id, gampong_id, nama, deskripsi, geometry_type, latitude, longitude, geojson_geometry, properties_json, recorded_at)
SELECT l.id, g.id, v.nama, v.deskripsi, v.geom_type, v.lat, v.lng, v.geojson, v.props, v.rec_date
FROM (
    SELECT 'mangrove' AS lslug, 'gampong-sungai-pauh' AS gslug, 'Sabuk Mangrove Estuari Sungai Pauh' AS nama,
           'Hamparan mangrove alami penyangga pasang rob dan erosi di muara Sungai Pauh arah Kuala Langsa.' AS deskripsi,
           'Polygon' AS geom_type, NULL AS lat, NULL AS lng,
           '{"type":"Polygon","coordinates":[[[97.9862,4.4968],[97.9918,4.4968],[97.9924,4.5015],[97.9868,4.5018],[97.9862,4.4968]]]}' AS geojson,
           '{"domain":"lingkungan-sda","luas_ha":48.5,"kerapatan_persen":74,"jenis_dominan":"Rhizophora apiculata","rekomendasi":"Lanjutkan penyulaman bibit mangrove pada zona tepi yang terbuka."}' AS props,
           '2026-05-21' AS rec_date
    UNION ALL
    SELECT 'lahan-hijau-pertanian', 'gampong-pondok-keumuning', 'Zona Kebun Produktif Pondok Keumuning',
           'Hamparan lahan kebun campuran dan area resapan air di bagian hulu Pondok Keumuning.' ,
           'Polygon', NULL, NULL,
           '{"type":"Polygon","coordinates":[[[97.9245,4.4485],[97.9315,4.4485],[97.9320,4.4545],[97.9250,4.4542],[97.9245,4.4485]]]}',
           '{"domain":"potensi-desa","komoditas":"Sawit Rakyat & Hortikultura","luas_ha":32.4,"status_lahan":"Produktif / Resapan","rekomendasi":"Pertahankan ruang resapan dan kembangkan sumur resapan komunal."}',
           '2026-05-21'
    UNION ALL
    SELECT 'jalur-drainase-primer', 'gampong-pondok-pabrik', 'Saluran Drainase Primer Pondok Pabrik — Sidodadi',
           'Jalur pembuangan air utama melintasi Pondok Pabrik menuju saluran penghubung di Sidodadi.',
           'LineString', NULL, NULL,
           '{"type":"LineString","coordinates":[[97.9592,4.4622],[97.9635,4.4628],[97.9675,4.4619]]}',
           '{"domain":"infrastruktur","lebar_m":2.4,"kondisi":"Sedang (Perlu Normalisasi)","sedimentasi":"Tinggi","rekomendasi":"Jadwalkan pengerukan sedimen sebelum puncak musim hujan."}',
           '2026-05-20'
    UNION ALL
    SELECT 'koridor-jalan-evakuasi', 'gampong-sungai-pauh', 'Koridor Evakuasi Jalan Sungai Pauh — Titik Kumpul Sidodadi',
           'Rute jalan utama evakuasi banjir warga Sungai Pauh dan Matang Seulimeng menuju titik kumpul Gampong Sidodadi.',
           'LineString', NULL, NULL,
           '{"type":"LineString","coordinates":[[97.9796,4.4785],[97.9762,4.4730],[97.9722,4.4675],[97.9698,4.4642],[97.9679,4.4617]]}',
           '{"domain":"evakuasi","lebar_jalan_m":7.5,"perkerasan":"Aspal Hotmix","akses_kendaraan":"Roda 4 & Truk Evakuasi","rekomendasi":"Pasang rambu reflektif evakuasi di simpang Matang Seulimeng dan Sidorejo."}',
           '2026-05-20'
    UNION ALL
    SELECT 'fasilitas-kesehatan-pendidikan', 'gampong-sidorejo', 'Pos Kesehatan & Balai Siaga Warga Sidodadi–Sidorejo',
           'Titik layanan kesehatan darurat dan posko koordinasi warga di perbatasan Sidodadi dan Sidorejo.',
           'Point', 4.4634000, 97.9688000,
           '{"type":"Point","coordinates":[97.9688,4.4634]}',
           '{"domain":"potensi-desa","jenis_fasilitas":"Poskesdes & Balai Siaga","kapasitas":180,"kondisi":"Baik / Aktif","status":"Siap Operasional","rekomendasi":"Lengkapi stok P3K banjir dan perangkat komunikasi Sisfor darurat."}',
           '2026-05-20'
) v
JOIN map_layers l ON l.slug = v.lslug
LEFT JOIN gampong g ON g.slug = v.gslug
WHERE NOT EXISTS (
    SELECT 1 FROM map_features mf WHERE mf.layer_id = l.id AND mf.nama = v.nama
);
