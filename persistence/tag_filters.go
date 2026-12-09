package persistence

import (
	"context"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
)

// taggedSongIDs selects the songs carrying tagName that the current user may see: their own tags,
// plus the shared AI tags written by any admin if they have the ai_tags permission. An empty source
// matches either source. The subquery is uncorrelated, so it uses the tag_name index only once.
func (r sqlRepository) taggedSongIDs(ctx context.Context, tagName any, source string) SelectBuilder {
	owner := Or{Eq{"t.user_id": loggedUser(ctx).ID}}
	if r.hasFeaturePermission(ctx, model.FeatureAITags) {
		owner = append(owner, And{
			Eq{"t.source": model.MediaFileTagSourceAI},
			Expr("t.user_id IN (SELECT id FROM user WHERE is_admin)"),
		})
	}
	cond := And{Eq{"t.tag_name": tagName}, owner}
	if source != "" {
		cond = append(cond, Eq{"t.source": source})
	}
	return Select("t.media_file_id").From("media_file_tag t").Where(cond)
}

// SongTagFilter matches the songs carrying tagName that the user in ctx may see.
func SongTagFilter(ctx context.Context, tagName, source string) Sqlizer {
	r := sqlRepository{}
	return Expr("media_file.id IN (?)", r.taggedSongIDs(ctx, tagName, source))
}

// albumUserTagFilter matches albums where at least half of the available songs carry the tag. Tags
// belong to songs, so a lower bar would list an album under every tag any one of its songs has.
func albumUserTagFilter(ctx context.Context) filterFunc {
	return func(_ string, value any) Sqlizer {
		tagged := sqlRepository{}.taggedSongIDs(ctx, value, "")
		return Expr(`album.id IN (
			SELECT mf.album_id FROM media_file mf
			WHERE mf.missing = false
				AND mf.album_id IN (SELECT album_id FROM media_file WHERE id IN (?))
			GROUP BY mf.album_id
			HAVING 2 * sum(mf.id IN (?)) >= count(*))`, tagged, tagged)
	}
}
