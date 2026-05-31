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

-- name: CreateUserToken :exec
INSERT INTO user_tokens (user_id, identifier, value, type, expires_at)
VALUES ($1, $2, $3, $4, $5);

-- name: GetUserTokenByIdentifier :one
SELECT *
FROM user_tokens 
WHERE identifier = $1
LIMIT 1;

-- name: GetUserTokenByUserIDAndType :one
SELECT *
FROM user_tokens
WHERE user_id = $1 AND type = $2
ORDER BY created_at DESC
LIMIT 1;

-- name: MarkUserVerified :exec
UPDATE users
SET
    verified_at = now()
WHERE id = $1;

-- name: DeleteUserTokenByUserIDAndType :exec
DELETE FROM user_tokens 
WHERE user_id = $1 AND type = $2;

-- name: CountUserTokensByUserIDAndType :one
SELECT COUNT(*)
FROM user_tokens
WHERE user_id = $1 AND type = $2;

-- name: UpdateUserPassword :exec
UPDATE users
SET 
    password = $1, 
    updated_at = now()
WHERE id = $2;
