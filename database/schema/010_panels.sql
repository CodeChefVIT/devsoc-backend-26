-- +goose Up
CREATE TABLE panels (
  panel_no INT UNIQUE NOT NULL,
  panel_json JSONB NOT NULL,
  updated_at TIMESTAMP NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE panels;