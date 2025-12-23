-- name: CreateComment :one
INSERT INTO comment (
    id,
    team_id,
    comment,
    round,
    created_by
)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetCommentByRound :one
SELECT *
FROM comment
WHERE team_id = $1 AND round = $2;

-- name: GetAllComments :many
SELECT *
FROM comment
WHERE team_id = $1;

-- name: CommentExistsByRound :one
SELECT EXISTS (
    SELECT 1
    FROM comment
    WHERE team_id = $1 AND round = $2
);

-- name: UpdateComment :one
UPDATE comment
SET comment = $1
WHERE team_id = $2 and round = $3
RETURNING *;

-- name: DeleteComment :exec
DELETE FROM comment WHERE team_id = $1 and round = $2;