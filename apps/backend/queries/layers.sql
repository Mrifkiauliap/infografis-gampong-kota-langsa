-- name: ListMapLayerCategories :many
SELECT id, parent_id, slug, nama, COALESCE(icon_key, '') AS icon_key,
       COALESCE(description, '') AS description, sort_order
FROM map_layer_categories
ORDER BY sort_order ASC, id ASC;

-- name: GetMapLayerCategoryByID :one
SELECT id, parent_id, slug, nama, COALESCE(icon_key, '') AS icon_key,
       COALESCE(description, '') AS description, sort_order
FROM map_layer_categories
WHERE id = ?
LIMIT 1;

-- name: MapLayerCategoryExists :one
SELECT COUNT(*) AS total
FROM map_layer_categories
WHERE id = ?;

-- name: InsertMapLayerCategory :execresult
INSERT INTO map_layer_categories (
    parent_id, slug, nama, icon_key, description, sort_order
) VALUES (?, ?, ?, ?, ?, ?);

-- name: UpdateMapLayerCategory :execrows
UPDATE map_layer_categories
SET parent_id = ?, slug = ?, nama = ?, icon_key = ?, description = ?, sort_order = ?
WHERE id = ?;

-- name: DeleteMapLayerCategoryByID :execrows
DELETE FROM map_layer_categories
WHERE id = ?;

-- name: CountChildMapLayerCategories :one
SELECT COUNT(*) AS total
FROM map_layer_categories
WHERE parent_id = ?;

-- name: CountMapLayersByCategoryID :one
SELECT COUNT(*) AS total
FROM map_layers
WHERE category_id = ?;

-- name: ListMapLayers :many
SELECT id, category_id, slug, nama, geometry_type, color_hex,
       COALESCE(icon_key, '') AS icon_key,
       COALESCE(description, '') AS description,
       COALESCE(default_attributes_json, '') AS default_attributes_json,
       default_visible, sort_order, is_active
FROM map_layers
WHERE (CAST(sqlc.arg(active_filter) AS SIGNED) = -1 OR is_active = CAST(sqlc.arg(active_filter) AS SIGNED))
ORDER BY category_id ASC, sort_order ASC, id ASC;

-- name: GetMapLayerBySlug :one
SELECT id, category_id, slug, nama, geometry_type, color_hex,
       COALESCE(icon_key, '') AS icon_key,
       COALESCE(description, '') AS description,
       COALESCE(default_attributes_json, '') AS default_attributes_json,
       default_visible, sort_order, is_active
FROM map_layers
WHERE slug = ?
LIMIT 1;

-- name: GetMapLayerByID :one
SELECT id, category_id, slug, nama, geometry_type, color_hex,
       COALESCE(icon_key, '') AS icon_key,
       COALESCE(description, '') AS description,
       COALESCE(default_attributes_json, '') AS default_attributes_json,
       default_visible, sort_order, is_active
FROM map_layers
WHERE id = ?
LIMIT 1;

-- name: InsertMapLayer :execresult
INSERT INTO map_layers (
    category_id, slug, nama, geometry_type, color_hex, icon_key,
    description, default_attributes_json, default_visible, sort_order, is_active
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateMapLayer :execrows
UPDATE map_layers
SET category_id = ?, slug = ?, nama = ?, geometry_type = ?, color_hex = ?,
    icon_key = ?, description = ?, default_attributes_json = ?,
    default_visible = ?, sort_order = ?, is_active = ?
WHERE id = ?;

-- name: DeleteMapLayerByID :execrows
DELETE FROM map_layers
WHERE id = ?;

-- name: ListMapFeaturesByLayerID :many
SELECT mf.id, mf.layer_id, mf.gampong_id, mf.nama, COALESCE(mf.deskripsi, '') AS deskripsi,
       mf.geometry_type, mf.latitude, mf.longitude, mf.geojson_geometry,
       COALESCE(mf.properties_json, '') AS properties_json, mf.recorded_at,
       COALESCE(g.slug, '') AS gampong_slug
FROM map_features mf
LEFT JOIN gampong g ON g.id = mf.gampong_id
WHERE mf.layer_id = ?
ORDER BY mf.id ASC;

-- name: InsertMapFeature :execresult
INSERT INTO map_features (
    layer_id, gampong_id, nama, deskripsi, geometry_type,
    latitude, longitude, geojson_geometry, properties_json, recorded_at, created_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateMapFeature :execrows
UPDATE map_features
SET layer_id = ?, gampong_id = ?, nama = ?, deskripsi = ?, geometry_type = ?,
    latitude = ?, longitude = ?, geojson_geometry = ?, properties_json = ?,
    recorded_at = ?, updated_at = UTC_TIMESTAMP()
WHERE id = ?;

-- name: DeleteMapFeatureByID :execrows
DELETE FROM map_features
WHERE id = ?;

-- name: DeleteMapFeaturesByLayerID :exec
DELETE FROM map_features
WHERE layer_id = ?;

-- name: InsertImportLog :execresult
INSERT INTO import_logs (
    user_id, import_type, filename, total_rows, success_rows, failed_rows, error_summary_json
) VALUES (?, ?, ?, ?, ?, ?, ?);
