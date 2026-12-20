-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1;

-- name: UpsertUserByEmail :one
-- Returns the existing user for this email, or creates one. The no-op
-- DO UPDATE (instead of DO NOTHING) is what makes RETURNING yield a row
-- on conflict, so two concurrent first logins cannot race to a unique
-- violation on users.email.
INSERT INTO users (email, name, avatar_url)
VALUES ($1, $2, $3)
ON CONFLICT (email) DO UPDATE SET email = users.email
RETURNING *;
