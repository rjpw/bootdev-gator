-- name: CreateFeed :one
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

-- name: GetFeeds :many
SELECT feeds.name, feeds.url, users.name as created_by
FROM feeds
INNER JOIN users
ON feeds.user_id = users.id;

-- name: GetFeed :one
SELECT * FROM feeds
WHERE id = $1;

-- name: GetFeedByName :one
SELECT * FROM feeds
WHERE name = $1;

-- name: GetFeedByUrl :one
SELECT * FROM feeds
WHERE url = $1;

-- name: GetNextFeedToFetch :one
SELECT id, name, url, last_fetched_at FROM feeds
  ORDER BY last_fetched_at ASC NULLS FIRST
  LIMIT 1;

-- name: MarkFeedFetched :exec
UPDATE feeds
SET updated_at = LOCALTIMESTAMP, last_fetched_at = LOCALTIMESTAMP
WHERE id = $1;