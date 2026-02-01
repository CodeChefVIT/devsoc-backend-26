-- +goose Up
CREATE TABLE users (
  id UUID PRIMARY KEY NOT NULL,
  team_id TEXT NULL,
  name TEXT NULL,
  email TEXT UNIQUE NOT NULL,
  phone_no VARCHAR(10) UNIQUE NULL,
  reg_no TEXT UNIQUE NULL,
  gender VARCHAR(1) NULL,
  hostel_block TEXT NULL,
  room_no INT NULL,
  github_profile TEXT NULL,
  residency TEXT NOT NULL DEFAULT 'dayscholar' CHECK (residency IN ('hosteller', 'dayscholar')),
  role TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('admin', 'user', 'leader')),
  is_leader BOOLEAN NOT NULL DEFAULT false,
  is_banned BOOLEAN NOT NULL DEFAULT false,
  is_profile_complete BOOLEAN NOT NULL DEFAULT false,
  google_id TEXT UNIQUE NULL,
  google_profile_pic TEXT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE users;