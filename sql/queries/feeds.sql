-- name: CreateFeeds :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: ResetFeeds :exec
TRUNCATE TABLE feeds;

-- name: GetFeeds :many
SELECT 
feeds.name, 
feeds.url, 
users.name 
FROM feeds 
LEFT JOIN users 
ON feeds.user_id = users.id;


-- name: GetFeedsUrlForUrl :one
SELECT id FROM feeds WHERE url = $1;
