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
