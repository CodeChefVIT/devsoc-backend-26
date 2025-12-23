-- name: CreateScore :one
INSERT INTO score (
    id,
    team_id,
    team_name,
    design,
    implementation,
    presentation,
    round,
    panel
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetScoreByTeamAndRound :one
SELECT *
FROM score
WHERE team_id = $1 AND round = $2;

-- name: GetAllScores :many
SELECT * FROM score;

-- name: GetScoresByRound :many
SELECT * FROM score
WHERE round = $1;

-- name: GetScoresByTeam :many
SELECT * FROM score
WHERE team_id = $1;

-- name: GetScoreByID :one
SELECT * FROM score
WHERE id = $1;

-- name: UpdateScore :one
UPDATE score
SET
    design = $2,
    implementation = $3,
    presentation = $4
WHERE id = $1
RETURNING *;

-- name: UpdatePanel :one
UPDATE score
SET panel = $2
WHERE id = $1
RETURNING *;

-- name: DeleteScore :one
DELETE FROM score
WHERE id = $1
RETURNING id;
