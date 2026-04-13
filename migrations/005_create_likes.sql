-- +goose Up
CREATE TABLE IF NOT EXISTS likes (
    id INT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    post_id INT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(post_id, user_id)
);

-- +goose Down
DROP TABLE IF EXISTS likes;