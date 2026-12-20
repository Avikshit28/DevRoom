-- name: CreateRefreshToken :exec
INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
VALUES ($1, $2, $3);

-- name: ConsumeRefreshToken :one
UPDATE refresh_tokens
SET revoked_at = now()
WHERE token_hash = $1
  AND revoked_at IS NULL
  AND expires_at > now()
RETURNING user_id;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = now()
WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: RevokeAllRefreshTokensForUser :exec
UPDATE refresh_tokens
SET revoked_at = now()
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: GetRefreshTokenOwner :one
-- Looks up a refresh token whatever its state. ConsumeRefreshToken returns no
-- row for an expired, revoked OR already-used token, so it cannot say whose
-- token it was; this can, which is what lets a reuse revoke the whole family.
SELECT user_id FROM refresh_tokens
WHERE token_hash = $1;
