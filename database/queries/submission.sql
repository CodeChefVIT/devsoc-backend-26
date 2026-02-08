-- name: Submission :one
SELECT EXISTS (
    SELECT 1
    FROM submission
    WHERE team_id = $1
);
-- name: CreateSubmission :one
INSERT INTO submission (
    id,
    title,
    description,
    track,
    github_link,
    figma_link,
    other_link,
    team_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING *;

-- name: UpdateSubmission :one
UPDATE submission
SET
    title = $1,
    github_link = $2,
    figma_link = $3,
    other_link = $4,
    description = $5
WHERE team_id = $6
RETURNING *;

-- name: GetSubmissionByTeamID :one
SELECT * FROM submission WHERE team_id = $1;
-- name: GetAllSubmissions :many
SELECT * FROM submission ORDER BY created_at DESC;