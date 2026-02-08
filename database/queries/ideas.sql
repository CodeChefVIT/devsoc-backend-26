-- name: GetIdeasByTrack :many
SELECT * FROM ideas
WHERE ($1::text IS NULL OR title ILIKE '%' || $1 || '%' OR track ILIKE '%' || $1 || '%')
AND ($2::UUID IS NULL OR id > $2)
ORDER BY id
LIMIT $3::INTEGER;

-- name: GetAllIdeas :many
SELECT * FROM ideas
WHERE ($1::uuid IS NULL OR id > $1::uuid)
ORDER BY id
LIMIT $2;

-- name: Ideas :one
SELECT EXISTS (
    SELECT 1
    FROM ideas
    WHERE team_id = $1
);

-- name: SetIsSelectedByTeamID :exec
UPDATE ideas SET is_selected = $2
WHERE team_id = $1;

-- name: GetIdeasByTeamID :one
SELECT * from ideas WHERE team_id  = $1;

-- name: UpdateIdea :one
UPDATE ideas
SET
    title = COALESCE($2, title),
    description = COALESCE($3, description),
    track = COALESCE($4, track),
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: GetIdeaByTeamID :one
SELECT id, title, track, description
FROM ideas WHERE team_id  = $1
LIMIT 1;

-- name: DeleteIdea :exec
DELETE FROM ideas WHERE id=$1;

-- name: GetIdea :one
SELECT * FROM ideas WHERE id = $1 LIMIT 1;

-- name: ListIdeas :many
SELECT *
FROM ideas
WHERE id > $1
ORDER BY id
LIMIT $2::INTEGER;

-- name: CreateIdea :one
INSERT INTO ideas (id, title, description, track, team_id, is_selected) 
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;
