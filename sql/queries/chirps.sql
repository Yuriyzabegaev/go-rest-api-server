-- name: CreateChirp :one
INSERT INTO chirps (id, created_at, updated_at, body, user_id)
VALUES (
    gen_random_uuid(), NOW(), NOW(), $1, $2
)
RETURNING *;

-- name: ListChirps :many
SELECT * FROM chirps
where user_id = coalesce(sqlc.narg('UserID'), user_id)
ORDER BY created_at ASC;

-- name: GetChirpById :one
SELECT * FROM chirps
where id = $1
ORDER BY created_at ASC;

-- name: DeleteChirpById :one
DELETE FROM chirps
where id = $1 AND user_id = $2
RETURNING *;
