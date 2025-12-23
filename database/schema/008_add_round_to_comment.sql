-- +goose Up

ALTER TABLE comment
ADD COLUMN round INTEGER NOT NULL DEFAULT 0;

-- +goose Down

ALTER TABLE comment
DROP COLUMN round;