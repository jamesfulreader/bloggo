-- name: ListPosts :many
SELECT * FROM posts ORDER BY created_at DESC;

-- name: CreatePost :one
INSERT INTO posts (title, content) VALUES ($1, $2) RETURNING *;

-- name: GetPost :one
SELECT * FROM posts WHERE id = $1;

-- name: DeletePost :exec
DELETE FROM posts WHERE id = $1;

-- name: UpdatePost :one
UPDATE posts SET title = $2, content = $3 WHERE id = $1 RETURNING *;

-- name: UpdatePostPartial :one
UPDATE posts SET title = COALESCE($2, title), content = COALESCE($3, content) WHERE id = $1 RETURNING *;
