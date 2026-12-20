-- name: CreateInvite :one
INSERT INTO invites (room_id, role, token_hash, created_by, expires_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, expires_at;

-- name: ConsumeInvite :one
-- Single-use and atomic: the WHERE clause is what makes a second attempt
-- return no row, so a reused link cannot join anybody.
UPDATE invites
SET used_at = now(), used_by = $2
WHERE token_hash = $1
  AND used_at IS NULL
  AND expires_at > now()
RETURNING room_id, role;
