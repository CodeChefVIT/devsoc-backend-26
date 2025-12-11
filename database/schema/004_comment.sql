-- +goose Up
CREATE TABLE comment (
  id UUID PRIMARY KEY UNIQUE NOT NULL,
  team_id UUID NOT NULL,
  comment JSON NOT NULL,
  created_by TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE comment;