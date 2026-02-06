-- +goose Up
ALTER TABLE users
ALTER COLUMN room_no TYPE TEXT;

-- +goose Down
ALTER TABLE users
ALTER COLUMN room_no TYPE INT;
