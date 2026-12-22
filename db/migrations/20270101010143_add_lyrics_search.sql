-- +goose Up
-- Searchable lyrics text, one row per media file (with empty text when it has none), filled in the
-- background by core/lyrics.Indexer. stamp says which version of the song's lyrics the row holds.
-- +goose StatementBegin
CREATE TABLE media_file_lyrics (
    id INTEGER PRIMARY KEY,
    media_file_id VARCHAR NOT NULL UNIQUE REFERENCES media_file(id) ON DELETE CASCADE,
    stamp VARCHAR NOT NULL DEFAULT '',
    lines JSONB NOT NULL DEFAULT '[]',
    search_text TEXT NOT NULL DEFAULT ''
);
-- +goose StatementEnd
-- +goose StatementBegin
CREATE VIRTUAL TABLE media_file_lyrics_fts USING fts5(
    search_text,
    content='media_file_lyrics', content_rowid='id',
    tokenize='unicode61 remove_diacritics 2'
);
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER media_file_lyrics_fts_ai AFTER INSERT ON media_file_lyrics BEGIN
    INSERT INTO media_file_lyrics_fts(rowid, search_text) VALUES (NEW.id, NEW.search_text);
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER media_file_lyrics_fts_ad AFTER DELETE ON media_file_lyrics BEGIN
    INSERT INTO media_file_lyrics_fts(media_file_lyrics_fts, rowid, search_text) VALUES ('delete', OLD.id, OLD.search_text);
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER media_file_lyrics_fts_au AFTER UPDATE OF search_text ON media_file_lyrics
WHEN OLD.search_text IS NOT NEW.search_text BEGIN
    INSERT INTO media_file_lyrics_fts(media_file_lyrics_fts, rowid, search_text) VALUES ('delete', OLD.id, OLD.search_text);
    INSERT INTO media_file_lyrics_fts(rowid, search_text) VALUES (NEW.id, NEW.search_text);
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER IF EXISTS media_file_lyrics_fts_au;
DROP TRIGGER IF EXISTS media_file_lyrics_fts_ad;
DROP TRIGGER IF EXISTS media_file_lyrics_fts_ai;
DROP TABLE IF EXISTS media_file_lyrics_fts;
DROP TABLE IF EXISTS media_file_lyrics;
