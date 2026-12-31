-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (token, created_at, issued_at, user_id, expires_at, revoked_at)
VALUES (
  $1, NOW(), NOW(), $2, NOW() + INTERVAL '60 days', NULL
)
RETURNING *;
