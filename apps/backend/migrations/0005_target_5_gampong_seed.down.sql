-- 0005_target_5_gampong_seed.down.sql
DELETE FROM infrastructure_plans;
DELETE FROM evacuation_snapshots;
DELETE FROM map_features;
DELETE FROM gampong_indicators;
DELETE FROM gampong_sdg_parameters;
DELETE FROM gampong_sdg_scores;
DELETE FROM gampong_statistics;
DELETE FROM gampong;
DELETE FROM map_layers WHERE slug IN ('titik-kumpul-evakuasi','batas-kecamatan-big','permukiman-big','jaringan-jalan-big','sungai-alur-big','garis-pantai-big');
DELETE FROM map_layer_categories WHERE slug IN ('evakuasi-titik-kumpul','referensi-big');
DELETE rp FROM role_permissions rp JOIN permissions p ON p.id = rp.permission_id WHERE p.code IN ('evacuation:write','infrastructure:write');
DELETE FROM permissions WHERE code IN ('evacuation:write','infrastructure:write');
