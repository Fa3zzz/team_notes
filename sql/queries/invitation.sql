-- name: CreateInvitation :one
INSERT INTO invitations (team_id, invited_email, invited_by_user_id)
VALUES ($1, $2, $3)
RETURNING *;

-- name: AcceptOrDeclineInvitation :exec
DELETE FROM invitations
WHERE invited_email = $1;

-- name: GetInvitationById :one
SELECT *
FROM invitations
WHERE id = $1;