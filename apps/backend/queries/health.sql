-- name: GetLatestStatisticsDate :one
SELECT COALESCE(DATE_FORMAT(MAX(updated_at), '%Y-%m-%d'), '') AS latest_date
FROM gampong_statistics;
