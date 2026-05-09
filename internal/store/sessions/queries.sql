-- name: CreateSession :exec
INSERT INTO session (user_id, token, expires_at, ip_address, user_agent)
VALUES ($1, $2, $3, $4, $5);

-- name: GetSessionByToken :one
SELECT * FROM session 
WHERE token = $1;

-- name: DeleteSessionByID :exec
DELETE FROM session WHERE id = $1;

-- name: DeleteSessionByToken :exec
DELETE FROM session 
WHERE token = $1;
