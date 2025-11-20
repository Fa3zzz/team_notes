-- +goose Up
ALTER TABLE notes
ADD COLUMN team_id INT REFERENCES teams(id) ON DELETE CASCADE;
-- +goose Down
ALTER TABLE notes
DROP COLUMN IF EXISTS team_id;