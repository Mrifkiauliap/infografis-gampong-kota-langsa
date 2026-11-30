-- name: ListGampongMedia :many
SELECT id, COALESCE(title, '') AS title, COALESCE(caption, '') AS caption,
       file_path, mime_type, is_cover, sort_order, created_at
FROM gampong_media
WHERE gampong_id = ?
ORDER BY is_cover DESC, sort_order ASC, id ASC;

-- name: GetMediaByID :one
SELECT id, gampong_id, COALESCE(title, '') AS title, COALESCE(caption, '') AS caption,
       file_path, mime_type, is_cover, sort_order, created_at
FROM gampong_media
WHERE id = ?
LIMIT 1;

-- name: ClearGampongMediaCover :exec
UPDATE gampong_media
SET is_cover = 0
WHERE gampong_id = ? AND is_cover = 1;

-- name: InsertGampongMedia :execresult
INSERT INTO gampong_media (
    gampong_id, uploaded_by, title, caption, file_path, mime_type, is_cover, sort_order
) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: DeleteMediaByID :execrows
DELETE FROM gampong_media
WHERE id = ?;
