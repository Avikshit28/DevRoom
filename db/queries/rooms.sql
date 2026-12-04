-- name: CreateRoom :one
INSERT INTO rooms (created_by, title)
VALUES ($1, $2)
RETURNING *;

-- name: GetRoom :one
SELECT * FROM rooms
WHERE id = $1;

-- name: AddParticipant :exec
INSERT INTO participants (room_id, user_id, role)
VALUES ($1, $2, $3);

-- name: GetParticipantRole :one
SELECT role FROM participants
WHERE room_id = $1 AND user_id = $2;

-- name: ListRoomsForUser :many
SELECT r.id, r.title, r.created_at, p.role
FROM rooms r
JOIN participants p ON p.room_id = r.id
WHERE p.user_id = $1
ORDER BY r.created_at DESC;