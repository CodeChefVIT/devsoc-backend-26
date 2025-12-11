-- +goose Up
CREATE TABLE teams (
  id UUID PRIMARY KEY UNIQUE NOT NULL,
  name TEXT NOT NULL,
  team_size INT NOT NULL,
  round_qualified INT DEFAULT 0,
  code TEXT UNIQUE NOT NULL,
  is_banned BOOLEAN NOT NULL,
  total_score INTEGER NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE teams;