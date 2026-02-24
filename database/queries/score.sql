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
VALUES ($1, $2, $3, $4, $5, $6, $7,$8)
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
WHERE id = $1 AND round = $2
RETURNING *;

-- name: GetLeaderboard :many
WITH TotalScores AS (
    SELECT
        team_id,
        team_name,
        SUM(design + implementation + presentation) AS overall_total
    FROM score
    GROUP BY team_id, team_name
)
SELECT
    s.team_id,
    s.team_name,
    t.code,
    s.round,
    s.design,
    s.implementation,
    s.presentation,
    (s.design + s.implementation + s.presentation) AS round_total,
    ts.overall_total
FROM score s
JOIN TotalScores ts
  ON ts.team_id = s.team_id
 AND ts.team_name = s.team_name
JOIN teams t
  ON t.id = s.team_id
WHERE
    (
        sqlc.narg(cursor_total)::bigint IS NULL
        OR (
            ts.overall_total < sqlc.narg(cursor_total)::bigint
            OR (
                ts.overall_total = sqlc.narg(cursor_total)::bigint
                AND s.team_id < sqlc.narg(cursor_team_id)::uuid
            )
        )
    )
    AND (
        sqlc.narg(name)::text IS NULL
        OR s.team_name ILIKE '%' || sqlc.narg(name)::text || '%'
    )
ORDER BY
    ts.overall_total DESC,
    s.team_id DESC,
    s.round ASC
LIMIT $1;
