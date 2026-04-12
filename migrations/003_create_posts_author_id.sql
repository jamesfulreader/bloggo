-- +goose Up
ALTER TABLE posts ADD COLUMN IF NOT EXISTS author_id UUID REFERENCES users(id);

-- +goose Down
ALTER TABLE posts DROP COLUMN IF EXISTS author_id;