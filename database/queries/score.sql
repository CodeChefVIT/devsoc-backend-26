-- name: CreateScore :one
INSERT INTO score (
    id,
    team_id,
    design,
    implementation,
    presentation,
    round,
    panel
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;
-- name: GetScoreByTeamAndRound :one
SELECT *
FROM score
WHERE team_id = $1 AND round = $2;
