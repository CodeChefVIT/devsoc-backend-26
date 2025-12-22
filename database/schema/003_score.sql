-- +goose Up
CREATE TABLE score (
  id UUID PRIMARY KEY UNIQUE NOT NULL,
  team_id UUID NOT NULL,
  team_name TEXT NOT NULL,
  design INT NOT NULL DEFAULT 0,
  implementation INT NOT NULL DEFAULT 0,
  presentation INT NOT NULL DEFAULT 0,
  round INT NOT NULL DEFAULT 0,
  panel JSON NOT NULL
);

-- +goose Down
DROP TABLE score;