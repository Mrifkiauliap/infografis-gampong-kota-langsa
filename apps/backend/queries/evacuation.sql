-- name: ListEvacuationSnapshots :many
SELECT es.id, es.gampong_id, COALESCE(g.nama, '') AS gampong_nama, COALESCE(g.slug, '') AS gampong_slug,
       es.nama_lokasi, es.asal_lat, es.asal_lng, es.tujuan_nama, es.tujuan_lat, es.tujuan_lng,
       es.ahc_hazard_level, COALESCE(es.ahc_parameters_json, '') AS ahc_parameters_json,
       COALESCE(es.route_geojson, '') AS route_geojson, es.kedalaman_cm,
       COALESCE(es.periode_bulan, '') AS periode_bulan, COALESCE(es.catatan, '') AS catatan,
       es.created_at, es.updated_at
FROM evacuation_snapshots es
LEFT JOIN gampong g ON g.id = es.gampong_id
WHERE (CAST(sqlc.arg(gampong_id) AS UNSIGNED) = 0 OR es.gampong_id = CAST(sqlc.arg(gampong_id) AS UNSIGNED))
  AND (CAST(sqlc.arg(ahc_hazard_level) AS CHAR) = '' OR es.ahc_hazard_level = sqlc.arg(ahc_hazard_level))
ORDER BY es.created_at DESC, es.id DESC;

-- name: GetEvacuationSnapshotByID :one
SELECT es.id, es.gampong_id, COALESCE(g.nama, '') AS gampong_nama, COALESCE(g.slug, '') AS gampong_slug,
       es.nama_lokasi, es.asal_lat, es.asal_lng, es.tujuan_nama, es.tujuan_lat, es.tujuan_lng,
       es.ahc_hazard_level, COALESCE(es.ahc_parameters_json, '') AS ahc_parameters_json,
       COALESCE(es.route_geojson, '') AS route_geojson, es.kedalaman_cm,
       COALESCE(es.periode_bulan, '') AS periode_bulan, COALESCE(es.catatan, '') AS catatan,
       es.created_at, es.updated_at
FROM evacuation_snapshots es
LEFT JOIN gampong g ON g.id = es.gampong_id
WHERE es.id = ?
LIMIT 1;

-- name: InsertEvacuationSnapshot :execresult
INSERT INTO evacuation_snapshots (
    gampong_id, nama_lokasi, asal_lat, asal_lng, tujuan_nama, tujuan_lat, tujuan_lng,
    ahc_hazard_level, ahc_parameters_json, route_geojson, kedalaman_cm, periode_bulan, catatan, created_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateEvacuationSnapshot :execrows
UPDATE evacuation_snapshots
SET gampong_id = ?, nama_lokasi = ?, asal_lat = ?, asal_lng = ?,
    tujuan_nama = ?, tujuan_lat = ?, tujuan_lng = ?,
    ahc_hazard_level = ?, ahc_parameters_json = ?, route_geojson = ?,
    kedalaman_cm = ?, periode_bulan = ?, catatan = ?, updated_at = UTC_TIMESTAMP()
WHERE id = ?;

-- name: DeleteEvacuationSnapshotByID :execrows
DELETE FROM evacuation_snapshots
WHERE id = ?;
