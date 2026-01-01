-- +goose Up
ALTER TABLE users ADD CONSTRAINT fk_users_team
  FOREIGN KEY (team_id) REFERENCES teams(id) ON UPDATE CASCADE ON DELETE CASCADE;

-- +goose Down
ALTER TABLE users DROP CONSTRAINT IF EXISTS fk_users_team;"