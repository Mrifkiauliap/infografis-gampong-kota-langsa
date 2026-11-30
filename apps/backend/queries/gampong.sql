-- name: ListKecamatan :many
SELECT id, kode_kecamatan, nama
FROM kecamatan
ORDER BY kode_kecamatan ASC;

-- name: KecamatanExistsByID :one
SELECT COUNT(*) AS total
FROM kecamatan
WHERE id = ?;

-- name: ListAvailableYears :many
SELECT DISTINCT tahun
FROM (
    SELECT tahun FROM gampong_statistics
    UNION
    SELECT tahun FROM gampong_sdg_scores
    UNION
    SELECT tahun FROM gampong_indicators
) years
ORDER BY tahun DESC;

-- name: ListAvailablePeriods :many
SELECT DISTINCT tahun, bulan
FROM (
    SELECT tahun, bulan FROM gampong_statistics
    UNION
    SELECT tahun, bulan FROM gampong_sdg_scores
    UNION
    SELECT tahun, bulan FROM gampong_indicators
) periods
ORDER BY tahun DESC, bulan DESC;

-- name: ListGampongAvailablePeriods :many
SELECT DISTINCT tahun, bulan
FROM (
    SELECT gs.tahun, gs.bulan FROM gampong_statistics gs WHERE gs.gampong_id = sqlc.arg(gampong_id)
    UNION
    SELECT gsc.tahun, gsc.bulan FROM gampong_sdg_scores gsc WHERE gsc.gampong_id = sqlc.arg(gampong_id)
    UNION
    SELECT gi.tahun, gi.bulan FROM gampong_indicators gi WHERE gi.gampong_id = sqlc.arg(gampong_id)
) p
ORDER BY tahun DESC, bulan DESC;

-- name: CountFilteredGampong :one
SELECT COUNT(*) AS total
FROM gampong g
JOIN kecamatan k ON k.id = g.kecamatan_id
WHERE (CAST(sqlc.arg(kecamatan_id) AS UNSIGNED) = 0 OR g.kecamatan_id = CAST(sqlc.arg(kecamatan_id) AS UNSIGNED))
  AND (CAST(sqlc.arg(kategori) AS CHAR) = '' OR g.kategori = sqlc.arg(kategori))
  AND (CAST(sqlc.arg(status) AS CHAR) = '' OR g.status = sqlc.arg(status))
  AND (CAST(sqlc.arg(search) AS CHAR) = '' OR g.nama LIKE sqlc.arg(search_like) OR k.nama LIKE sqlc.arg(search_like) OR g.kode_gampong LIKE sqlc.arg(search_like));

-- name: ListFilteredGampong :many
SELECT g.id, g.slug, g.kode_gampong, g.nama, COALESCE(g.kategori, '') AS kategori,
       g.status, g.is_evacuation_hub, g.center_lat, g.center_lng,
       k.id AS kecamatan_id, k.nama AS kecamatan_nama,
       CAST(COALESCE((
           SELECT gm.id
           FROM gampong_media gm
           WHERE gm.gampong_id = g.id
           ORDER BY gm.is_cover DESC, gm.sort_order ASC, gm.id ASC
           LIMIT 1
       ), 0) AS UNSIGNED) AS cover_media_id
FROM gampong g
JOIN kecamatan k ON k.id = g.kecamatan_id
WHERE (CAST(sqlc.arg(kecamatan_id) AS UNSIGNED) = 0 OR g.kecamatan_id = CAST(sqlc.arg(kecamatan_id) AS UNSIGNED))
  AND (CAST(sqlc.arg(kategori) AS CHAR) = '' OR g.kategori = sqlc.arg(kategori))
  AND (CAST(sqlc.arg(status) AS CHAR) = '' OR g.status = sqlc.arg(status))
  AND (CAST(sqlc.arg(search) AS CHAR) = '' OR g.nama LIKE sqlc.arg(search_like) OR k.nama LIKE sqlc.arg(search_like) OR g.kode_gampong LIKE sqlc.arg(search_like))
ORDER BY g.is_evacuation_hub DESC, g.nama ASC
LIMIT ? OFFSET ?;

-- name: ListGampongBoundaries :many
SELECT g.id, g.slug, g.kode_gampong, g.nama, COALESCE(g.kategori, '') AS kategori,
       g.is_evacuation_hub, g.center_lat, g.center_lng, g.boundary_geojson,
       k.nama AS kecamatan_nama
FROM gampong g
JOIN kecamatan k ON k.id = g.kecamatan_id
WHERE g.boundary_geojson IS NOT NULL AND g.boundary_geojson != ''
  AND (CAST(sqlc.arg(kecamatan_id) AS UNSIGNED) = 0 OR g.kecamatan_id = CAST(sqlc.arg(kecamatan_id) AS UNSIGNED))
  AND (CAST(sqlc.arg(status) AS CHAR) = '' OR g.status = sqlc.arg(status))
ORDER BY g.is_evacuation_hub DESC, g.nama ASC;

-- name: GetGampongBySlug :one
SELECT g.id, g.slug, g.kode_gampong, g.nama, COALESCE(g.kategori, '') AS kategori,
       COALESCE(g.deskripsi, '') AS deskripsi, g.status, g.is_evacuation_hub, g.center_lat, g.center_lng,
       k.id AS kecamatan_id, k.nama AS kecamatan_nama
FROM gampong g
JOIN kecamatan k ON k.id = g.kecamatan_id
WHERE g.slug = ?
  AND (CAST(sqlc.arg(status) AS CHAR) = '' OR g.status = sqlc.arg(status))
LIMIT 1;

-- name: GetGampongByID :one
SELECT id, kecamatan_id, kode_gampong, slug, nama, COALESCE(kategori, '') AS kategori,
       COALESCE(deskripsi, '') AS deskripsi, center_lat, center_lng,
       COALESCE(boundary_geojson, '') AS boundary_geojson, is_evacuation_hub, status
FROM gampong
WHERE id = ?
LIMIT 1;

-- name: GampongExistsByID :one
SELECT COUNT(*) AS total
FROM gampong
WHERE id = ?;

-- name: InsertGampong :execresult
INSERT INTO gampong (
    kecamatan_id, kode_gampong, slug, nama, kategori, deskripsi,
    center_lat, center_lng, boundary_geojson, is_evacuation_hub, status
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateGampong :execrows
UPDATE gampong
SET kecamatan_id = ?, kode_gampong = ?, slug = ?, nama = ?, kategori = ?, deskripsi = ?,
    center_lat = ?, center_lng = ?, boundary_geojson = ?, is_evacuation_hub = ?, status = ?, updated_at = UTC_TIMESTAMP()
WHERE id = ?;

-- name: DeleteGampongByID :execrows
DELETE FROM gampong
WHERE id = ?;

-- name: GetLatestGampongPeriod :one
SELECT y.tahun, y.bulan
FROM (
    SELECT gs.tahun, gs.bulan FROM gampong_statistics gs WHERE gs.gampong_id = sqlc.arg(gampong_id)
    UNION ALL
    SELECT gsc.tahun, gsc.bulan FROM gampong_sdg_scores gsc WHERE gsc.gampong_id = sqlc.arg(gampong_id)
    UNION ALL
    SELECT gi.tahun, gi.bulan FROM gampong_indicators gi WHERE gi.gampong_id = sqlc.arg(gampong_id)
) y
ORDER BY y.tahun DESC, y.bulan DESC
LIMIT 1;

-- name: GetGampongStatisticsByPeriod :one
SELECT luas_wilayah_km2, jumlah_penduduk, kepala_keluarga, garis_pantai_km,
       ekosistem_mangrove_ha, COALESCE(sumber_data, '') AS sumber_data
FROM gampong_statistics
WHERE gampong_id = ? AND tahun = ? AND bulan = ?
LIMIT 1;

-- name: UpsertGampongStatistics :exec
INSERT INTO gampong_statistics (
    gampong_id, tahun, bulan, luas_wilayah_km2, jumlah_penduduk, kepala_keluarga,
    garis_pantai_km, ekosistem_mangrove_ha, sumber_data, updated_by, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, UTC_TIMESTAMP())
ON DUPLICATE KEY UPDATE
    luas_wilayah_km2 = VALUES(luas_wilayah_km2),
    jumlah_penduduk = VALUES(jumlah_penduduk),
    kepala_keluarga = VALUES(kepala_keluarga),
    garis_pantai_km = VALUES(garis_pantai_km),
    ekosistem_mangrove_ha = VALUES(ekosistem_mangrove_ha),
    sumber_data = VALUES(sumber_data),
    updated_by = VALUES(updated_by),
    updated_at = UTC_TIMESTAMP();

-- name: ListSDGGoals :many
SELECT id, code, title, icon_key, color_hex, sort_order
FROM sdg_goals
ORDER BY sort_order ASC, id ASC;

-- name: ListGampongSDGScoresByPeriod :many
SELECT sg.code, sg.title, sg.icon_key, sg.color_hex, gs.score, gs.score_source, COALESCE(gs.notes, '') AS notes
FROM gampong_sdg_scores gs
JOIN sdg_goals sg ON sg.id = gs.sdg_goal_id
WHERE gs.gampong_id = ? AND gs.tahun = ? AND gs.bulan = ?
ORDER BY sg.sort_order ASC, sg.id ASC;

-- name: UpsertGampongSDGScore :exec
INSERT INTO gampong_sdg_scores (gampong_id, sdg_goal_id, tahun, bulan, score, score_source, notes, updated_by, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, UTC_TIMESTAMP())
ON DUPLICATE KEY UPDATE
    score = VALUES(score),
    score_source = VALUES(score_source),
    notes = VALUES(notes),
    updated_by = VALUES(updated_by),
    updated_at = UTC_TIMESTAMP();

-- name: ListGampongSDGParametersByPeriod :many
SELECT sp.id, sg.code AS sdg_code, sp.param_name, sp.param_value, sp.target_value,
       sp.unit, COALESCE(sp.notes, '') AS notes
FROM gampong_sdg_parameters sp
JOIN sdg_goals sg ON sg.id = sp.sdg_goal_id
WHERE sp.gampong_id = ? AND sp.tahun = ? AND sp.bulan = ?
ORDER BY sg.sort_order ASC, sp.sort_order ASC, sp.id ASC;

-- name: DeleteGampongSDGParametersByGoalPeriod :exec
DELETE FROM gampong_sdg_parameters
WHERE gampong_id = ? AND sdg_goal_id = ? AND tahun = ? AND bulan = ?;

-- name: InsertGampongSDGParameter :exec
INSERT INTO gampong_sdg_parameters (
    gampong_id, sdg_goal_id, tahun, bulan, param_name, param_value, target_value,
    unit, notes, sort_order, updated_by, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, UTC_TIMESTAMP());

-- name: ListGampongIndicatorsByPeriod :many
SELECT code, label, value_numeric, unit, color_key, sort_order
FROM gampong_indicators
WHERE gampong_id = ? AND tahun = ? AND bulan = ?
ORDER BY sort_order ASC, id ASC;

-- name: DeleteGampongIndicatorsByPeriod :exec
DELETE FROM gampong_indicators
WHERE gampong_id = ? AND tahun = ? AND bulan = ?;

-- name: InsertGampongIndicator :exec
INSERT INTO gampong_indicators (
    gampong_id, tahun, bulan, code, label, value_numeric, unit, color_key, sort_order, updated_by, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, UTC_TIMESTAMP());
