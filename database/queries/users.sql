-- name: CreateUser :exec
INSERT INTO users (
  id,
  team_id,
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
  is_verified,
  is_banned,
  is_profile_complete
) VALUES (
  $1, $2, $3, $4, $5, $6,
  $7, $8, $9, $10,
  $11, $12, $13, $14, $15
);

-- name: UserExistsByEmail :one
SELECT EXISTS (
  SELECT 1
  FROM users
  WHERE email = $1
);

-- name: GetUserIDByEmail :one
SELECT id
FROM users
WHERE email = $1;

-- name: GetTeamIDByEmail :one
SELECT team_id
FROM users
WHERE email = $1;

