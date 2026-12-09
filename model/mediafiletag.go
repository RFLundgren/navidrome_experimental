package model

import (
	"context"
	"time"
)

// Tag source values distinguish tags written by the AI Auto-Tagging plugin
// (via the Subsonic setUserTag.view API) from tags a human added themselves
// (via the native REST /mediaFileTag API) - see MediaFileTagRepository.
const (
	MediaFileTagSourceAI   = "ai"
	MediaFileTagSourceUser = "user"
)

type MediaFileTag struct {
	UserID      string    `structs:"user_id"       json:"userId"`
	MediaFileID string    `structs:"media_file_id" json:"mediaFileId"`
	TagName     string    `structs:"tag_name"      json:"tagName"`
	Source      string    `structs:"source"        json:"source"`
	CreatedAt   time.Time `structs:"created_at"    json:"createdAt"`
}

// TagCount is a distinct tag value paired with how many songs carry it, and
// how many albums have it on at least half their songs. Used by the AI Tags /
// My Tags dashboards to render a chip index without a separate call per tag.
type TagCount struct {
	TagName    string `db:"tag_name"    json:"tagName"`
	Count      int    `db:"count"       json:"count"`
	AlbumCount int    `db:"album_count" json:"albumCount"`
}

// MediaFileTagRepository stores per-user tags on media files. Every tag has
// a source (MediaFileTagSourceAI or MediaFileTagSourceUser) recording who/
// what wrote it. TagsForSong, AllTagNames, SongIDsForTag, and TagCounts take
// a source filter; pass "" to match tags of any source.
type MediaFileTagRepository interface {
	TagSong(ctx context.Context, mediaFileID, tagName, source string) error
	UntagSong(ctx context.Context, mediaFileID, tagName string) error
	TagsForSong(ctx context.Context, mediaFileID, source string) ([]string, error)
	AllTagNames(ctx context.Context, source string) ([]string, error)
	SongIDsForTag(ctx context.Context, tagName, source string) ([]string, error)
	TagCounts(ctx context.Context, source string) ([]TagCount, error)
}
