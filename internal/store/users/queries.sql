-- name: CreateUser :one
INSERT INTO
    users (public_id, first_name, last_name, email, password)
VALUES
    ($1, $2, $3, $4, $5) 
RETURNING
    id,
    public_id,
    last_name,
    verified_at;

-- name: GetUser :one
SELECT
    id,
    public_id,
    first_name,
    last_name,
    email,
    verified_at,
    created_at,
    updated_at
FROM
    users
WHERE
    public_id = $1;

-- name: GetUserIDByEmail :one
SELECT id FROM users WHERE email = $1;

-- name: GetUserIDAndPasswordByEmail :one
SELECT id, password FROM users WHERE email = $1;

-- name: DeleteUserByID :exec
DELETE FROM users WHERE id = $1;

-- name: CreateVerification :exec
INSERT INTO verification (user_id, identifier, value, type, expires_at)
VALUES ($1, $2, $3, $4, $5);
