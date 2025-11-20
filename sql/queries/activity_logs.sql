-- name: CreateActivityLog :one
INSERT INTO activity_logs (team_id, user_id, action, target_id)
VALUES ($1, $2, $3, $4)
RETURNING *;