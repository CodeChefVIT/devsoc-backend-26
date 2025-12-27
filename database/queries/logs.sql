-- name: CreateLog :exec
INSERT INTO logs (
  type,
  method,
  url,
  ip_address,
  user_agent,
  body,
  created_by
) VALUES (
  $1, $2, $3, $4, $5, $6, $7
);

-- name: GetLogsByUser :many
SELECT
  id,
  type,
  method,
  url,
  ip_address,
  user_agent,
  body,
  created_by,
  created_at
FROM logs
WHERE created_by = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: GetRecentLogs :many
SELECT
  id,
  type,
  method,
  url,
  ip_address,
  user_agent,
  body,
  created_by,
  created_at
FROM logs
ORDER BY created_at DESC
LIMIT $1;
