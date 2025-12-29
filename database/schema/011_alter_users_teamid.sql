-- +goose Up
ALTER TABLE users
ALTER COLUMN team_id TYPE uuid
USING team_id::uuid;

-- +goose Down
ALTER TABLE users
ALTER COLUMN team_id TYPE text;