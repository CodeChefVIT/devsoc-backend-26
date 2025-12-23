-- name: CreateComment :one
INSERT INTO comment (
    id,
    team_id,
    comment,
    created_by
)
VALUES ($1, $2, $3, $4)
RETURNING *;
