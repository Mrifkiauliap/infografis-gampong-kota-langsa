-- name: CountFilteredUsers :one
SELECT COUNT(*) AS total
FROM users u
WHERE (CAST(sqlc.arg(role_id) AS UNSIGNED) = 0 OR u.role_id = CAST(sqlc.arg(role_id) AS UNSIGNED))
  AND (CAST(sqlc.arg(active_filter) AS SIGNED) = -1 OR u.is_active = CAST(sqlc.arg(active_filter) AS SIGNED))
  AND (CAST(sqlc.arg(search) AS CHAR) = '' OR u.name LIKE sqlc.arg(search_like) OR u.email LIKE sqlc.arg(search_like));

-- name: ListFilteredUsers :many
SELECT u.id, u.name, u.email, u.is_active, u.last_login_at, u.created_at, u.updated_at,
       r.id AS role_id, r.slug AS role_slug, r.name AS role_name
FROM users u
JOIN roles r ON r.id = u.role_id
WHERE (CAST(sqlc.arg(role_id) AS UNSIGNED) = 0 OR u.role_id = CAST(sqlc.arg(role_id) AS UNSIGNED))
  AND (CAST(sqlc.arg(active_filter) AS SIGNED) = -1 OR u.is_active = CAST(sqlc.arg(active_filter) AS SIGNED))
  AND (CAST(sqlc.arg(search) AS CHAR) = '' OR u.name LIKE sqlc.arg(search_like) OR u.email LIKE sqlc.arg(search_like))
ORDER BY u.id DESC
LIMIT ? OFFSET ?;

-- name: GetUserWithRoleByID :one
SELECT u.id, u.name, u.email, u.is_active, u.last_login_at, u.created_at, u.updated_at,
       r.id AS role_id, r.slug AS role_slug, r.name AS role_name
FROM users u
JOIN roles r ON r.id = u.role_id
WHERE u.id = ?
LIMIT 1;

-- name: UserEmailExists :one
SELECT COUNT(*) AS total
FROM users
WHERE email = ?;

-- name: RoleExistsByID :one
SELECT COUNT(*) AS total
FROM roles
WHERE id = ?;

-- name: UpdateUserAdminFields :exec
UPDATE users
SET name = ?, role_id = ?, is_active = ?, updated_at = UTC_TIMESTAMP()
WHERE id = ?;

-- name: DeleteUserByID :execrows
DELETE FROM users
WHERE id = ?;
