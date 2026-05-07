-- name: CreateUser :one
INSERT INTO
    users (public_id, first_name, last_name, email, password)
VALUES
    ($1, $2, $3, $4, $5) 
RETURNING
    id,
    public_id,
    last_name;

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
    public_id = $1
LIMIT 1;

-- name: GetUserByInternalID :one
SELECT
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
    id = $1
LIMIT 1;

-- name: GetUserByEmail :one
SELECT 
    id,
    public_id,
    first_name,
    last_name,
    email,
    verified_at,
    created_at,
    updated_at 
FROM users 
WHERE email = $1
LIMIT 1;

-- name: GetUserAndPasswordByEmail :one
SELECT * FROM users 
WHERE email = $1
LIMIT 1;

-- name: DeleteUserByID :exec
DELETE FROM users WHERE id = $1;

-- name: CreateVerification :exec
INSERT INTO verification (user_id, identifier, value, type, expires_at)
VALUES ($1, $2, $3, $4, $5);

-- name: GetVerificationByIdentifier :one
SELECT *
FROM verification 
WHERE identifier = $1
LIMIT 1;

-- name: MarkUserVerified :exec
UPDATE users
SET
    verified_at = now()
WHERE id = $1;

-- name: DeleteVerificationByUserID :exec
DELETE FROM verification WHERE user_id = $1;
