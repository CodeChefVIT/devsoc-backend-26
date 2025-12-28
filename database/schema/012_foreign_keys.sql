-- +goose Up
ALTER TABLE users ADD CONSTRAINT fk_users_team
  FOREIGN KEY (team_id) REFERENCES teams(id) ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE logs ADD CONSTRAINT fk_logs_user_email
  FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE users DROP CONSTRAINT IF EXISTS fk_users_team;
ALTER TABLE logs DROP CONSTRAINT IF EXISTS fk_logs_user_email;