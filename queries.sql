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

-- Users queries

-- name: CreateUser :one
INSERT INTO users (username, email, password_hash, role) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = $1;

-- name: ListUsers :many
SELECT * FROM users ORDER BY created_at DESC;

-- name: UpdateUser :one
UPDATE users SET username = $2, email = $3, role = $4, updated_at = NOW() WHERE id = $1 RETURNING *;

-- name: UpdateUserPassword :one
UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1 RETURNING *;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

-- Comments queries

-- name: CreateComment :one
INSERT INTO comments (post_id, author_id, content) VALUES ($1, $2, $3) RETURNING *;

-- name: GetComment :one
SELECT * FROM comments WHERE id = $1;

-- name: ListCommentsByPost :many
SELECT * FROM comments WHERE post_id = $1 ORDER BY created_at DESC;

-- name: ListCommentsByUser :many
SELECT * FROM comments WHERE author_id = $1 ORDER BY created_at DESC;

-- name: UpdateComment :one
UPDATE comments SET content = $2, updated_at = NOW() WHERE id = $1 RETURNING *;

-- name: DeleteComment :exec
DELETE FROM comments WHERE id = $1;

-- Likes queries

-- name: LikePost :one
INSERT INTO likes (post_id, user_id) VALUES ($1, $2) RETURNING *;

-- name: UnlikePost :exec
DELETE FROM likes WHERE post_id = $1 AND user_id = $2;

-- name: GetLike :one
SELECT * FROM likes WHERE post_id = $1 AND user_id = $2;

-- name: ListLikesByPost :many
SELECT * FROM likes WHERE post_id = $1 ORDER BY created_at DESC;

-- name: CountLikesByPost :one
SELECT COUNT(*) FROM likes WHERE post_id = $1;

-- name: ListLikedPostsByUser :many
SELECT p.* FROM posts p
INNER JOIN likes l ON p.id = l.post_id
WHERE l.user_id = $1
ORDER BY l.created_at DESC;
