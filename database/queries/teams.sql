-- name: CreateTeam :one
INSERT INTO teams (
  id,
  name,
  team_size,
  round_qualified,
  code,
  is_banned,
  total_score
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetTeamById :one
SELECT *
FROM teams
WHERE id = $1;

-- name: GetTeamByCode :one
SELECT *
FROM teams
WHERE code = $1;

-- name: GetTeamIDByCode :one
SELECT id
FROM teams
WHERE code = $1;

-- name: GetAllTeams :many
SELECT *
FROM teams;

-- name: UpdateTeam :exec
UPDATE teams
SET name = $1,
    team_size = $2,
    round_qualified = $3,
    is_banned = $4,
    total_score = $5
WHERE id = $6;

-- name: UpdateTeamName :exec
UPDATE teams
SET name = $1
WHERE id = $2;


-- name: GetTeamByTrack :many
SELECT t.id, t.name, t.team_size, t.round_qualified, t.code, t.is_banned, i.title, i.description, i.track
FROM teams t
LEFT JOIN ideas i ON i.team_id = t.id
WHERE i.track = $1;

-- name: GetTeamSizeByID :one
SELECT team_size
FROM teams
WHERE id = $1;

-- name: IncrementTeamSize :exec
UPDATE teams
SET team_size = team_size + 1
WHERE id = $1;

-- name: DecrementSize :exec
UPDATE teams
SET team_size = team_size - 1
WHERE id = $1;

-- name: GetTeamMembersByTeamID :many
SELECT
  id,
  name,
  email,
  phone_no,
  reg_no,
  gender,
  hostel_block,
  room_no,
  github_profile,
  role,
  is_leader,
  is_banned,
  is_profile_complete,
  created_at,
  updated_at
FROM users
WHERE team_id = $1;

-- name: NameExists :one
SELECT EXISTS (
  SELECT 1
  FROM teams
  WHERE name = $1
);

-- name: DeleteTeam :exec
DELETE FROM teams
WHERE id = $1;

-- name: UpdateRoundQualified :exec
UPDATE teams
SET round_qualified = round_qualified + 1
WHERE id = $1;

-- name: UpdateTeamScore :exec
UPDATE teams
SET total_score = total_score + $1
WHERE id = $2;
