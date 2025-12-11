-- +goose Up
CREATE TABLE logs (
  id UUID PRIMARY KEY NOT NULL,
  type TEXT NOT NULL,
  body JSON NOT NULL,
  created_by TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE logs;