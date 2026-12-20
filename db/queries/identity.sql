-- name: GetUserByIdentity :one
SELECT u.id, u.email, u.name, u.avatar_url, u.created_at
FROM users u
JOIN user_identities i ON i.user_id = u.id
WHERE i.provider = $1 AND i.provider_user_id = $2;

-- name: CreateIdentity :exec
-- DO NOTHING makes a repeat link (a double-clicked login) a no-op rather
-- than a primary-key violation; the identity already points at this user.
INSERT INTO user_identities (user_id, provider, provider_user_id, email)
VALUES ($1, $2, $3, $4)
ON CONFLICT (provider, provider_user_id) DO NOTHING;
