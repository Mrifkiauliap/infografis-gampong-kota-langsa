-- 0003_token_revocation.up.sql
-- Mendukung pencabutan access token saat logout & pembatalan sesi saat ubah/reset password

ALTER TABLE users
    ADD COLUMN token_invalid_before DATETIME(6) NULL AFTER last_login_at;

ALTER TABLE refresh_tokens
    ADD COLUMN session_id CHAR(32) NULL AFTER user_id,
    ADD KEY idx_refresh_tokens_session (session_id);

CREATE TABLE IF NOT EXISTS revoked_access_tokens (
    jti CHAR(32) NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    expires_at DATETIME NOT NULL,
    revoked_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (jti),
    KEY idx_revoked_access_expires (expires_at),
    CONSTRAINT fk_revoked_access_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
