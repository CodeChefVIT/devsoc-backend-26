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
  is_profile_complete,
  pass_hash
) VALUES (
  $1, $2, $3, $4, $5, $6,
  $7, $8, $9, $10,
  $11, $12, $13, $14, $15,
  $16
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

-- name: GetAllUsers :many
SELECT
  u.id,
  u.team_id,
  u.name,
  u.email,
  u.phone_no,
  u.reg_no,
  u.gender,
  u.hostel_block,
  u.room_no,
  u.github_profile,
  u.role,
  u.is_leader,
  u.is_verified,
  u.is_banned,
  u.is_profile_complete,
  t.round_qualified
FROM users u
JOIN teams t
  ON t.id = u.team_id
WHERE (
      $1 = ''
   OR u.name ILIKE '%' || $1 || '%'
   OR u.reg_no ILIKE '%' || $1 || '%'
   OR u.email ILIKE '%' || $1 || '%'
)
AND (
      $2::uuid IS NULL
   OR u.id > $2
)
AND (
      $4 = ''
   OR u.gender = $4
)
ORDER BY u.id
LIMIT $3;

-- name: GetUsersByGender :many
SELECT * FROM users WHERE gender = $1;

-- name: GetUsersByTeamId :many
SELECT
  name,
  email,
  reg_no,
  phone_no,
  hostel_block
FROM users
WHERE team_id = $1::uuid;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetTeamIDByEmail :one
SELECT team_id
FROM users
WHERE email = $1;

-- name: GetTeamLeaderByID :one
SELECT *
FROM users
WHERE team_id = $1::uuid
  AND is_leader = true;

-- name: BanUser :exec
UPDATE users
SET is_banned = TRUE
WHERE email = $1;

-- name: UnbanUser :exec
UPDATE users
SET is_banned = FALSE
WHERE email = $1;

-- name: UpdateTeamByEmail :exec
UPDATE users
SET team_id = $1
WHERE email = $2;

-- name: MarkUserAsVerified :exec
UPDATE users
SET is_verified = TRUE
WHERE email = $1;

-- name: GetUserByRegNo :one
SELECT *
FROM users
WHERE reg_no = $1;

-- name: CompleteUserProfile :exec
UPDATE users
SET
  name = $2,
  reg_no = $3,
  phone_no = $4,
  gender = $5,
  hostel_block = $6,
  room_no = $7,
  is_profile_complete = TRUE
WHERE email = $1;