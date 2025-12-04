-- name: CreateUser :one
INSERT INTO users (email, password_hash, role_id, feature_mask)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: ListUsers :many
SELECT u.*, r.name as role_name, r.permission_mask
FROM users u
LEFT JOIN roles r ON u.role_id = r.id
ORDER BY u.created_at DESC;

-- name: UpdateUserRole :one
UPDATE users 
SET role_id = $2
WHERE id = $1
RETURNING *;

-- name: UpdateUserFeatures :one
UPDATE users 
SET feature_mask = $2
WHERE id = $1
RETURNING *;