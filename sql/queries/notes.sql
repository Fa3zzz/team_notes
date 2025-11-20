-- name: CreateNotes :one
INSERT INTO notes (user_id, title, content, version)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: CreateTeamNotes :one
INSERT INTO notes (team_id, user_id, title, content, version)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetNoteVersion :one
SELECT version
FROM notes
WHERE id = $1;

-- name: GetAllPersonalNotes :many
SELECT *
FROM notes
WHERE user_id = $1 AND team_id IS NULL;

-- name: GetAllTeamNotes :many
SELECT *
FROM notes
WHERE team_id = $1 AND user_id = $2;

-- name: GetTeamIdByNoteId :one
SELECT team_id
FROM notes
WHERE id = $1;

-- name: UpdateNoteContent :one
UPDATE notes
SET content = content || '\n' || $1, version = $2, updated_at = NOW()
WHERE id = $3 AND team_id = $4
RETURNING *;
