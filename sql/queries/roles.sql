-- name: CreateRole :one
INSERT INTO roles (name, permission_mask)
VALUES ($1, $2)
RETURNING *;

-- name: GetRole :one
SELECT * FROM roles WHERE id = $1;

-- name: ListRoles :many
SELECT * FROM roles ORDER BY name;

-- name: UpdateRolePermissions :one
UPDATE roles 
SET permission_mask = $2
WHERE id = $1
RETURNING *;