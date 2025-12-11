-- +goose Up
ALTER TABLE users ADD CONSTRAINT fk_users_team FOREIGN KEY (team_id) REFERENCES teams(id) ON DELETE SET NULL;

ALTER TABLE score ADD CONSTRAINT fk_score_team FOREIGN KEY (team_id) REFERENCES teams(id) ON DELETE CASCADE;

ALTER TABLE comment ADD CONSTRAINT fk_comment_team FOREIGN KEY (team_id) REFERENCES teams(id) ON DELETE CASCADE;

ALTER TABLE comment ADD CONSTRAINT fk_comment_user_email FOREIGN KEY (created_by) REFERENCES users(email) ON DELETE CASCADE;

ALTER TABLE submission ADD CONSTRAINT fk_submission_team FOREIGN KEY (team_id) REFERENCES teams(id) ON DELETE CASCADE;

ALTER TABLE ideas ADD CONSTRAINT fk_idea_team FOREIGN KEY (team_id) REFERENCES teams(id) ON DELETE CASCADE;

ALTER TABLE logs ADD CONSTRAINT fk_logs_user_email FOREIGN KEY (created_by) REFERENCES users(email) ON DELETE CASCADE;

-- +goose Down

ALTER TABLE users DROP fk_users_team;
ALTER TABLE score DROP fk_score_team;
ALTER TABLE comment DROP fk_comment_team;
ALTER TABLE comment DROP fk_comment_user_email;
ALTER TABLE submission DROP fk_submission_team;
ALTER TABLE ideas DROP fk_idea_team;
ALTER TABLE logs DROP fk_logs_user_email;