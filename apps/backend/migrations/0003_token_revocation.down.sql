-- 0003_token_revocation.down.sql
DROP TABLE IF EXISTS revoked_access_tokens;

ALTER TABLE refresh_tokens
    DROP INDEX idx_refresh_tokens_session,
    DROP COLUMN session_id;

ALTER TABLE users
    DROP COLUMN token_invalid_before;
