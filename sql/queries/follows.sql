-- name: CreateFeedFollow :one
WITH created AS (
 INSERT INTO feed_follows (id,created_at,updated_at,user_id,feed_id)
 VALUES ($1,$2,$3,$4,$5)
 RETURNING *
)
SELECT created.*, users.name AS user_name, feeds.name AS feed_name
FROM created JOIN users ON users.id=created.user_id
JOIN feeds ON feeds.id=created.feed_id;

-- name: GetFeedFollowsForUser :many
SELECT feed_follows.*, users.name AS user_name, feeds.name AS feed_name
FROM feed_follows JOIN users ON users.id=feed_follows.user_id
JOIN feeds ON feeds.id=feed_follows.feed_id
WHERE feed_follows.user_id=$1 ORDER BY feed_follows.created_at, feed_follows.id;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows WHERE user_id=$1 AND feed_id=$2;
