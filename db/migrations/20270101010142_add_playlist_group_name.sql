-- +goose Up
ALTER TABLE playlist ADD COLUMN group_name VARCHAR(100) NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_playlist_owner_group ON playlist (owner_id, group_name);

-- +goose Down
DROP INDEX IF EXISTS idx_playlist_owner_group;
ALTER TABLE playlist DROP COLUMN group_name;
