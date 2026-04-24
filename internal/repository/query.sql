-- name: GetUserByID :one
SELECT id, phone_number, email, password, active
FROM "user"
WHERE id = $1;

-- name: GetUserByPhoneNumber :one
SELECT id, phone_number, email, password, active
FROM "user"
WHERE phone_number = $1;

-- name: CreateUser :one
INSERT INTO "user" (id, phone_number, email, password, active)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, phone_number, email, password, active;

-- name: GetRefreshTokenByUserID :one
SELECT id, token, user_id
FROM user_refresh_token
WHERE user_id = $1;

-- name: CreateRefreshToken :one
INSERT INTO user_refresh_token (token, user_id)
VALUES ($1, $2)
RETURNING id, token, user_id;

-- name: UpdateRefreshToken :exec
UPDATE user_refresh_token
SET token = $1
WHERE user_id = $2;