-- name: CreateUser :one
INSERT INTO
    users (public_id, first_name, last_name, email, password)
VALUES
    ($1, $2, $3, $4, $5) 
RETURNING
    public_id,
    is_verified,
    created_at,
    updated_at;

-- name: GetUser :one
SELECT
    id,
    public_id,
    first_name,
    last_name,
    email,
    is_verified,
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