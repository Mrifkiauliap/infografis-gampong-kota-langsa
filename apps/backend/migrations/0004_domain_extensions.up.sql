-- 0004_domain_extensions.up.sql
-- Perpanjangan skema: rekap bulanan + parameter manual SDGs, penanda titik kumpul gampong,
-- snapshot lokasi evakuasi (AHC pluggable), dan database rencana infrastruktur ke depan.

ALTER TABLE gampong
    ADD COLUMN is_evacuation_hub TINYINT(1) NOT NULL DEFAULT 0;

ALTER TABLE gampong_statistics
    ADD COLUMN bulan TINYINT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE gampong_statistics
    ADD UNIQUE KEY uq_gampong_stats_period (gampong_id, tahun, bulan);
ALTER TABLE gampong_statistics
    DROP INDEX uq_gampong_stats_year;

ALTER TABLE gampong_sdg_scores
    ADD COLUMN bulan TINYINT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE gampong_sdg_scores
    ADD COLUMN score_source VARCHAR(20) NOT NULL DEFAULT 'manual';
ALTER TABLE gampong_sdg_scores
    ADD UNIQUE KEY uq_gampong_sdg_period (gampong_id, sdg_goal_id, tahun, bulan);
ALTER TABLE gampong_sdg_scores
    DROP INDEX uq_gampong_sdg_year;

CREATE TABLE IF NOT EXISTS gampong_sdg_parameters (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    gampong_id BIGINT UNSIGNED NOT NULL,
    sdg_goal_id BIGINT UNSIGNED NOT NULL,
    tahun SMALLINT UNSIGNED NOT NULL,
    bulan TINYINT UNSIGNED NOT NULL DEFAULT 0,
    param_name VARCHAR(150) NOT NULL,
    param_value DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    target_value DECIMAL(12,2) NULL,
    unit VARCHAR(40) NOT NULL DEFAULT '',
    notes TEXT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    updated_by BIGINT UNSIGNED NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_sdg_param_lookup (gampong_id, tahun, bulan, sdg_goal_id),
    CONSTRAINT fk_sdg_param_gampong FOREIGN KEY (gampong_id) REFERENCES gampong (id) ON DELETE CASCADE,
    CONSTRAINT fk_sdg_param_goal FOREIGN KEY (sdg_goal_id) REFERENCES sdg_goals (id) ON DELETE RESTRICT,
    CONSTRAINT fk_sdg_param_user FOREIGN KEY (updated_by) REFERENCES users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE gampong_indicators
    ADD COLUMN bulan TINYINT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE gampong_indicators
    ADD UNIQUE KEY uq_gampong_indicator_period (gampong_id, tahun, bulan, code);
ALTER TABLE gampong_indicators
    DROP INDEX uq_gampong_indicator_year;

CREATE TABLE IF NOT EXISTS evacuation_snapshots (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    gampong_id BIGINT UNSIGNED NULL,
    nama_lokasi VARCHAR(180) NOT NULL,
    asal_lat DECIMAL(10,7) NOT NULL,
    asal_lng DECIMAL(10,7) NOT NULL,
    tujuan_nama VARCHAR(180) NOT NULL,
    tujuan_lat DECIMAL(10,7) NOT NULL,
    tujuan_lng DECIMAL(10,7) NOT NULL,
    ahc_hazard_level VARCHAR(50) NOT NULL DEFAULT 'belum_diklasifikasi',
    ahc_parameters_json LONGTEXT NULL,
    route_geojson LONGTEXT NULL,
    kedalaman_cm DECIMAL(8,2) NULL,
    periode_bulan VARCHAR(7) NULL,
    catatan TEXT NULL,
    created_by BIGINT UNSIGNED NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_evac_snap_gampong (gampong_id, created_at),
    KEY idx_evac_snap_ahc (ahc_hazard_level),
    CONSTRAINT fk_evac_snap_gampong FOREIGN KEY (gampong_id) REFERENCES gampong (id) ON DELETE SET NULL,
    CONSTRAINT fk_evac_snap_user FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS infrastructure_plans (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    gampong_id BIGINT UNSIGNED NOT NULL,
    nama_rencana VARCHAR(180) NOT NULL,
    kategori VARCHAR(80) NOT NULL,
    status_rencana VARCHAR(40) NOT NULL DEFAULT 'diusulkan',
    tahun_target SMALLINT UNSIGNED NULL,
    bulan_target TINYINT UNSIGNED NULL,
    estimasi_biaya DECIMAL(16,2) NULL,
    latitude DECIMAL(10,7) NULL,
    longitude DECIMAL(10,7) NULL,
    deskripsi TEXT NULL,
    created_by BIGINT UNSIGNED NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_infra_plan_gampong (gampong_id, status_rencana),
    CONSTRAINT fk_infra_plan_gampong FOREIGN KEY (gampong_id) REFERENCES gampong (id) ON DELETE CASCADE,
    CONSTRAINT fk_infra_plan_user FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
