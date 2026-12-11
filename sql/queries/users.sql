-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, hashed_password, email)
VALUES (
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2
)
RETURNING *;


-- name: DeleteUsers :execrows
DELETE FROM users;


-- name: GetUserByEmail :one
SELECT *
FROM
    users
WHERE
    email = $1;


-- name: UpdateUserEmailPassword :one
UPDATE
    users
SET
    updated_at = NOW(),
    hashed_password = $1,
    email = $2
WHERE
    id = $3
RETURNING *;
