-- +goose Up
CREATE TABLE submission (
  id UUID PRIMARY KEY UNIQUE NOT NULL,
  title TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  track TEXT NOT NULL DEFAULT '',
  github_link TEXT NOT NULL DEFAULT '',
  figma_link TEXT NOT NULL DEFAULT '',
  other_link TEXT NOT NULL DEFAULT '',
  team_id UUID NOT NULL UNIQUE,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE submission;