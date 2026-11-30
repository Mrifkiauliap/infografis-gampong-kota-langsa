-- name: ListInfrastructurePlans :many
SELECT ip.id, ip.gampong_id, g.nama AS gampong_nama, g.slug AS gampong_slug,
       ip.nama_rencana, ip.kategori, ip.status_rencana, ip.tahun_target, ip.bulan_target,
       ip.estimasi_biaya, ip.latitude, ip.longitude, COALESCE(ip.deskripsi, '') AS deskripsi,
       ip.created_at, ip.updated_at
FROM infrastructure_plans ip
JOIN gampong g ON g.id = ip.gampong_id
WHERE (CAST(sqlc.arg(gampong_id) AS UNSIGNED) = 0 OR ip.gampong_id = CAST(sqlc.arg(gampong_id) AS UNSIGNED))
  AND (CAST(sqlc.arg(status_rencana) AS CHAR) = '' OR ip.status_rencana = sqlc.arg(status_rencana))
ORDER BY ip.tahun_target ASC, ip.id DESC;

-- name: GetInfrastructurePlanByID :one
SELECT ip.id, ip.gampong_id, g.nama AS gampong_nama, g.slug AS gampong_slug,
       ip.nama_rencana, ip.kategori, ip.status_rencana, ip.tahun_target, ip.bulan_target,
       ip.estimasi_biaya, ip.latitude, ip.longitude, COALESCE(ip.deskripsi, '') AS deskripsi,
       ip.created_at, ip.updated_at
FROM infrastructure_plans ip
JOIN gampong g ON g.id = ip.gampong_id
WHERE ip.id = ?
LIMIT 1;

-- name: InsertInfrastructurePlan :execresult
INSERT INTO infrastructure_plans (
    gampong_id, nama_rencana, kategori, status_rencana, tahun_target, bulan_target,
    estimasi_biaya, latitude, longitude, deskripsi, created_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateInfrastructurePlan :execrows
UPDATE infrastructure_plans
SET gampong_id = ?, nama_rencana = ?, kategori = ?, status_rencana = ?, tahun_target = ?, bulan_target = ?,
    estimasi_biaya = ?, latitude = ?, longitude = ?, deskripsi = ?, updated_at = UTC_TIMESTAMP()
WHERE id = ?;

-- name: DeleteInfrastructurePlanByID :execrows
DELETE FROM infrastructure_plans
WHERE id = ?;
