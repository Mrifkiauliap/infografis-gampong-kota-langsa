-- name: ListPermissions :many
SELECT id, code, name, group_name, COALESCE(description, '') AS description
FROM permissions
ORDER BY group_name ASC, id ASC;

-- name: ListPermissionsByCodes :many
SELECT id, code
FROM permissions
WHERE code IN (sqlc.slice('codes'));

-- name: ListRolesWithUserCount :many
SELECT r.id, r.slug, r.name, COALESCE(r.description, '') AS description, r.is_system,
       r.created_at, r.updated_at,
       COUNT(u.id) AS user_count
FROM roles r
LEFT JOIN users u ON u.role_id = r.id
GROUP BY r.id
ORDER BY r.is_system DESC, r.id ASC;

-- name: ListAllRolePermissionPairs :many
SELECT rp.role_id, p.code
FROM role_permissions rp
JOIN permissions p ON p.id = rp.permission_id
ORDER BY rp.role_id ASC, p.id ASC;

-- name: GetRoleByID :one
SELECT r.id, r.slug, r.name, COALESCE(r.description, '') AS description, r.is_system,
       r.created_at, r.updated_at,
       (SELECT COUNT(*) FROM users u WHERE u.role_id = r.id) AS user_count
FROM roles r
WHERE r.id = ?
LIMIT 1;

-- name: RoleSlugExists :one
SELECT COUNT(*) AS total
FROM roles
WHERE slug = ?;

-- name: InsertRole :execresult
INSERT INTO roles (slug, name, description, is_system)
VALUES (?, ?, ?, 0);

-- name: UpdateRole :exec
UPDATE roles
SET name = ?, description = ?, updated_at = UTC_TIMESTAMP()
WHERE id = ?;

-- name: DeleteRolePermissionsByRoleID :exec
DELETE FROM role_permissions
WHERE role_id = ?;

-- name: InsertRolePermission :exec
INSERT IGNORE INTO role_permissions (role_id, permission_id)
VALUES (?, ?);

-- name: DeleteRoleByID :exec
DELETE FROM roles
WHERE id = ?;
