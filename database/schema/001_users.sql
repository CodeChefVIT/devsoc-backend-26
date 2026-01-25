-- +goose Up
CREATE TABLE users (
  id UUID PRIMARY KEY NOT NULL,
  team_id TEXT,
  name TEXT NOT NULL,
  email TEXT UNIQUE NOT NULL,
  phone_no VARCHAR(10) UNIQUE NOT NULL,
  reg_no TEXT UNIQUE NOT NULL,
  gender VARCHAR(1) NOT NULL,
  hostel_block TEXT NOT NULL,
  room_no INT NOT NULL,
  github_profile TEXT NOT NULL,
  role TEXT NOT NULL,
  is_leader BOOLEAN NOT NULL,
  is_verified BOOLEAN NOT NULL,
  is_banned BOOLEAN NOT NULL,
  is_profile_complete BOOLEAN NOT NULL,
  pass_hash TEXT NOT NULL,
);

-- +goose Down
DROP TABLE users;