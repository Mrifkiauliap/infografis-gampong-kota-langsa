-- name: FindAuthUserByEmail :one
SELECT u.id, u.name, u.email, u.password_hash, u.is_active, u.token_invalid_before,
       r.id AS role_id, r.slug AS role_slug, r.name AS role_name
FROM users u
JOIN roles r ON r.id = u.role_id
WHERE u.email = ?
LIMIT 1;

-- name: FindAuthUserByID :one
SELECT u.id, u.name, u.email, u.is_active, u.token_invalid_before,
       r.id AS role_id, r.slug AS role_slug, r.name AS role_name
FROM users u
JOIN roles r ON r.id = u.role_id
WHERE u.id = ?
LIMIT 1;

-- name: ListRolePermissionCodes :many
SELECT p.code
FROM role_permissions rp
JOIN permissions p ON p.id = rp.permission_id
WHERE rp.role_id = ?
ORDER BY p.id ASC;

-- name: UpdateUserLastLogin :exec
UPDATE users
SET last_login_at = ?
WHERE id = ?;

-- name: GetUserPasswordHash :one
SELECT password_hash
FROM users
WHERE id = ?
LIMIT 1;

-- name: UpdateUserPasswordHash :exec
UPDATE users
SET password_hash = ?, updated_at = UTC_TIMESTAMP()
WHERE id = ?;

-- name: CountOtherUsersByEmail :one
SELECT COUNT(*) AS total
FROM users
WHERE email = ? AND id <> ?;

-- name: UpdateOwnProfile :exec
UPDATE users
SET name = ?, email = ?, updated_at = UTC_TIMESTAMP()
WHERE id = ?;

-- name: SetUserTokenInvalidBefore :exec
UPDATE users
SET token_invalid_before = ?
WHERE id = ?;

-- name: CountUsers :one
SELECT COUNT(*) AS total
FROM users;

-- name: GetRoleIDBySlug :one
SELECT id
FROM roles
WHERE slug = ?
LIMIT 1;

-- name: InsertUser :execresult
INSERT INTO users (role_id, name, email, password_hash, is_active)
VALUES (?, ?, ?, ?, ?);

-- name: InsertRefreshToken :execresult
INSERT INTO refresh_tokens (user_id, session_id, token_hash, expires_at)
VALUES (?, ?, ?, ?);

-- name: FindRefreshTokenByHash :one
SELECT id, user_id, COALESCE(session_id, '') AS session_id, token_hash, expires_at, revoked_at
FROM refresh_tokens
WHERE token_hash = ?
LIMIT 1;

-- name: RevokeRefreshTokenByHash :execrows
UPDATE refresh_tokens
SET revoked_at = ?
WHERE token_hash = ? AND revoked_at IS NULL;

-- name: RevokeRefreshTokensBySessionID :exec
UPDATE refresh_tokens
SET revoked_at = ?
WHERE session_id = ? AND revoked_at IS NULL;

-- name: RevokeAllUserRefreshTokens :exec
UPDATE refresh_tokens
SET revoked_at = ?
WHERE user_id = ? AND revoked_at IS NULL;

-- name: IsAccessTokenRevoked :one
SELECT COUNT(*) AS total
FROM revoked_access_tokens
WHERE jti = ?
LIMIT 1;

-- name: RevokeAccessToken :exec
INSERT IGNORE INTO revoked_access_tokens (jti, user_id, expires_at, revoked_at)
VALUES (?, ?, ?, ?);

-- name: PurgeExpiredRevokedAccessTokens :exec
DELETE FROM revoked_access_tokens
WHERE expires_at < ?;
