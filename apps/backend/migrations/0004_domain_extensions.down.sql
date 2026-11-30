-- 0004_domain_extensions.down.sql
DROP TABLE IF EXISTS infrastructure_plans;
DROP TABLE IF EXISTS evacuation_snapshots;
DROP TABLE IF EXISTS gampong_sdg_parameters;

ALTER TABLE gampong_indicators
    ADD UNIQUE KEY uq_gampong_indicator_year (gampong_id, tahun, code),
    DROP INDEX uq_gampong_indicator_period,
    DROP COLUMN bulan;

ALTER TABLE gampong_sdg_scores
    ADD UNIQUE KEY uq_gampong_sdg_year (gampong_id, sdg_goal_id, tahun),
    DROP INDEX uq_gampong_sdg_period,
    DROP COLUMN score_source,
    DROP COLUMN bulan;

ALTER TABLE gampong_statistics
    ADD UNIQUE KEY uq_gampong_stats_year (gampong_id, tahun),
    DROP INDEX uq_gampong_stats_period,
    DROP COLUMN bulan;

ALTER TABLE gampong
    DROP COLUMN is_evacuation_hub;
