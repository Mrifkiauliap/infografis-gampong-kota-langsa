-- 0007_seed_hierarchical_indicators.down.sql
-- Hapus fitur contoh, 4 indikator custom baru, kembalikan kategori layer lama, dan hapus 4 sub-kategori baru.

DELETE FROM map_features
WHERE nama IN (
    'Sabuk Mangrove Estuari Sungai Pauh',
    'Zona Kebun Produktif Pondok Keumuning',
    'Saluran Drainase Primer Pondok Pabrik — Sidodadi',
    'Koridor Evakuasi Jalan Sungai Pauh — Titik Kumpul Sidodadi',
    'Pos Kesehatan & Balai Siaga Warga Sidodadi–Sidorejo'
);

DELETE FROM map_layers
WHERE slug IN (
    'lahan-hijau-pertanian',
    'jalur-drainase-primer',
    'koridor-jalan-evakuasi',
    'fasilitas-kesehatan-pendidikan'
);

UPDATE map_layers
SET category_id = COALESCE((SELECT id FROM (SELECT id FROM map_layer_categories WHERE slug = 'ancaman-bencana' LIMIT 1) t), category_id),
    geometry_type = IF(slug = 'risiko-banjir', 'polygon', geometry_type)
WHERE slug IN ('risiko-abrasi', 'risiko-banjir', 'risiko-rob');

UPDATE map_layers
SET category_id = COALESCE((SELECT id FROM (SELECT id FROM map_layer_categories WHERE slug = 'keanekaragaman-ekosistem' LIMIT 1) t), category_id)
WHERE slug IN ('mangrove', 'biodiversitas');

UPDATE map_layers
SET category_id = COALESCE((SELECT id FROM (SELECT id FROM map_layer_categories WHERE slug = 'infrastruktur-perencanaan' LIMIT 1) t), category_id)
WHERE slug = 'infrastruktur';

DELETE FROM map_layer_categories
WHERE slug IN (
    'hidrometeorologi-pesisir',
    'ekosistem-pesisir-mangrove',
    'jaringan-akses-drainase',
    'fasilitas-layanan-publik'
);
