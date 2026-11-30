-- 0001_init.up.sql
-- Skema awal MySQL 8.0+ / MariaDB 10.6+ (InnoDB, utf8mb4_unicode_ci)

CREATE TABLE IF NOT EXISTS roles (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    slug VARCHAR(60) NOT NULL,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(255) NULL,
    is_system TINYINT(1) NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_roles_slug (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS permissions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    code VARCHAR(80) NOT NULL,
    name VARCHAR(120) NOT NULL,
    group_name VARCHAR(60) NOT NULL,
    description VARCHAR(255) NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_permissions_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id BIGINT UNSIGNED NOT NULL,
    permission_id BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (role_id, permission_id),
    CONSTRAINT fk_role_permissions_role FOREIGN KEY (role_id) REFERENCES roles (id) ON DELETE CASCADE,
    CONSTRAINT fk_role_permissions_permission FOREIGN KEY (permission_id) REFERENCES permissions (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    role_id BIGINT UNSIGNED NOT NULL,
    name VARCHAR(120) NOT NULL,
    email VARCHAR(191) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    is_active TINYINT(1) NOT NULL DEFAULT 1,
    last_login_at DATETIME NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_users_email (email),
    KEY idx_users_role_active (role_id, is_active),
    CONSTRAINT fk_users_role FOREIGN KEY (role_id) REFERENCES roles (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL,
    token_hash CHAR(64) NOT NULL,
    expires_at DATETIME NOT NULL,
    revoked_at DATETIME NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_refresh_tokens_hash (token_hash),
    KEY idx_refresh_tokens_user_expires (user_id, expires_at),
    CONSTRAINT fk_refresh_tokens_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS kecamatan (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    kode_kecamatan VARCHAR(20) NOT NULL,
    nama VARCHAR(120) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_kecamatan_kode (kode_kecamatan)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS gampong (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    kecamatan_id BIGINT UNSIGNED NOT NULL,
    kode_gampong VARCHAR(20) NOT NULL,
    slug VARCHAR(150) NOT NULL,
    nama VARCHAR(150) NOT NULL,
    kategori VARCHAR(80) NULL,
    deskripsi TEXT NULL,
    center_lat DECIMAL(10,7) NULL,
    center_lng DECIMAL(10,7) NULL,
    boundary_geojson LONGTEXT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_gampong_kode (kode_gampong),
    UNIQUE KEY uq_gampong_slug (slug),
    KEY idx_gampong_kecamatan_status (kecamatan_id, status),
    KEY idx_gampong_nama (nama),
    CONSTRAINT fk_gampong_kecamatan FOREIGN KEY (kecamatan_id) REFERENCES kecamatan (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS gampong_media (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    gampong_id BIGINT UNSIGNED NOT NULL,
    uploaded_by BIGINT UNSIGNED NULL,
    title VARCHAR(150) NULL,
    caption TEXT NULL,
    file_path VARCHAR(255) NOT NULL,
    mime_type VARCHAR(80) NOT NULL,
    is_cover TINYINT(1) NOT NULL DEFAULT 0,
    sort_order INT NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_gampong_media_gampong (gampong_id, sort_order),
    CONSTRAINT fk_gampong_media_gampong FOREIGN KEY (gampong_id) REFERENCES gampong (id) ON DELETE CASCADE,
    CONSTRAINT fk_gampong_media_user FOREIGN KEY (uploaded_by) REFERENCES users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS gampong_statistics (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    gampong_id BIGINT UNSIGNED NOT NULL,
    tahun SMALLINT UNSIGNED NOT NULL,
    luas_wilayah_km2 DECIMAL(10,2) NULL,
    jumlah_penduduk INT UNSIGNED NULL,
    kepala_keluarga INT UNSIGNED NULL,
    garis_pantai_km DECIMAL(8,2) NULL,
    ekosistem_mangrove_ha DECIMAL(10,2) NULL,
    sumber_data VARCHAR(191) NULL,
    updated_by BIGINT UNSIGNED NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_gampong_stats_year (gampong_id, tahun),
    KEY idx_gampong_stats_tahun (tahun),
    CONSTRAINT fk_gampong_stats_gampong FOREIGN KEY (gampong_id) REFERENCES gampong (id) ON DELETE CASCADE,
    CONSTRAINT fk_gampong_stats_user FOREIGN KEY (updated_by) REFERENCES users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS sdg_goals (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    code VARCHAR(20) NOT NULL,
    title VARCHAR(150) NOT NULL,
    icon_key VARCHAR(60) NOT NULL,
    color_hex VARCHAR(7) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE KEY uq_sdg_goals_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS gampong_sdg_scores (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    gampong_id BIGINT UNSIGNED NOT NULL,
    sdg_goal_id BIGINT UNSIGNED NOT NULL,
    tahun SMALLINT UNSIGNED NOT NULL,
    score DECIMAL(5,2) NOT NULL,
    notes TEXT NULL,
    updated_by BIGINT UNSIGNED NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_gampong_sdg_year (gampong_id, sdg_goal_id, tahun),
    KEY idx_gampong_sdg_tahun (tahun),
    CONSTRAINT fk_gampong_sdg_gampong FOREIGN KEY (gampong_id) REFERENCES gampong (id) ON DELETE CASCADE,
    CONSTRAINT fk_gampong_sdg_goal FOREIGN KEY (sdg_goal_id) REFERENCES sdg_goals (id) ON DELETE RESTRICT,
    CONSTRAINT fk_gampong_sdg_user FOREIGN KEY (updated_by) REFERENCES users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS gampong_indicators (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    gampong_id BIGINT UNSIGNED NOT NULL,
    tahun SMALLINT UNSIGNED NOT NULL,
    code VARCHAR(60) NOT NULL,
    label VARCHAR(150) NOT NULL,
    value_numeric DECIMAL(6,2) NOT NULL,
    unit VARCHAR(20) NOT NULL DEFAULT '%',
    color_key VARCHAR(30) NOT NULL DEFAULT 'blue',
    sort_order INT NOT NULL DEFAULT 0,
    updated_by BIGINT UNSIGNED NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_gampong_indicator_year (gampong_id, tahun, code),
    KEY idx_gampong_indicator_tahun (tahun),
    CONSTRAINT fk_gampong_ind_gampong FOREIGN KEY (gampong_id) REFERENCES gampong (id) ON DELETE CASCADE,
    CONSTRAINT fk_gampong_ind_user FOREIGN KEY (updated_by) REFERENCES users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS map_layer_categories (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    slug VARCHAR(80) NOT NULL,
    nama VARCHAR(120) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE KEY uq_map_layer_cat_slug (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS map_layers (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    category_id BIGINT UNSIGNED NOT NULL,
    slug VARCHAR(100) NOT NULL,
    nama VARCHAR(150) NOT NULL,
    geometry_type VARCHAR(20) NOT NULL,
    color_hex VARCHAR(7) NOT NULL,
    icon_key VARCHAR(60) NULL,
    default_visible TINYINT(1) NOT NULL DEFAULT 0,
    sort_order INT NOT NULL DEFAULT 0,
    is_active TINYINT(1) NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    UNIQUE KEY uq_map_layers_slug (slug),
    KEY idx_map_layers_cat (category_id, sort_order),
    CONSTRAINT fk_map_layers_category FOREIGN KEY (category_id) REFERENCES map_layer_categories (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS map_features (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    layer_id BIGINT UNSIGNED NOT NULL,
    gampong_id BIGINT UNSIGNED NULL,
    nama VARCHAR(180) NOT NULL,
    deskripsi TEXT NULL,
    geometry_type VARCHAR(30) NOT NULL,
    latitude DECIMAL(10,7) NULL,
    longitude DECIMAL(10,7) NULL,
    geojson_geometry LONGTEXT NOT NULL,
    properties_json LONGTEXT NULL,
    recorded_at DATE NULL,
    created_by BIGINT UNSIGNED NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_map_features_layer (layer_id),
    KEY idx_map_features_gampong (gampong_id),
    CONSTRAINT fk_map_features_layer FOREIGN KEY (layer_id) REFERENCES map_layers (id) ON DELETE CASCADE,
    CONSTRAINT fk_map_features_gampong FOREIGN KEY (gampong_id) REFERENCES gampong (id) ON DELETE SET NULL,
    CONSTRAINT fk_map_features_user FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS import_logs (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL,
    import_type VARCHAR(50) NOT NULL,
    filename VARCHAR(255) NOT NULL,
    total_rows INT UNSIGNED NOT NULL DEFAULT 0,
    success_rows INT UNSIGNED NOT NULL DEFAULT 0,
    failed_rows INT UNSIGNED NOT NULL DEFAULT 0,
    error_summary_json LONGTEXT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_import_logs_user (user_id, created_at),
    CONSTRAINT fk_import_logs_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
