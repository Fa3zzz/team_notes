-- name: CreateTeam :one
INSERT INTO teams (owner_id, name)
VALUES ($1, $2)
RETURNING *;

-- name: GetAllTeamsForUser :many
SELECT t.*
FROM teams t
JOIN team_members tm ON t.id = tm.team_id
WHERE tm.user_id = $1 AND t.deleted_at IS NULL;

-- name: DeleteTeam :exec
UPDATE teams
SET deleted_at = NOW()
WHERE id = $1;

-- name: GetTeamByID :one
SELECT *
FROM teams
WHERE id = $1 AND deleted_at IS NULL;