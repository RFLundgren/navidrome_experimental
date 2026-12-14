package persistence

import (
	"context"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/pocketbase/dbx"
)

type mediaFileTagRepository struct {
	sqlRepository
}

func NewMediaFileTagRepository(db dbx.Builder) model.MediaFileTagRepository {
	r := &mediaFileTagRepository{}
	r.db = db
	r.tableName = "media_file_tag"
	return r
}

func (r *mediaFileTagRepository) TagSong(ctx context.Context, mediaFileID, tagName, source string) error {
	userID := loggedUser(ctx).ID
	cond := And{
		Eq{"user_id": userID},
		Eq{"media_file_id": mediaFileID},
		Eq{"tag_name": tagName},
	}
	exists, err := r.exists(ctx, cond)
	if err != nil || exists {
		return err
	}
	ins := Insert(r.tableName).
		Columns("user_id", "media_file_id", "tag_name", "source", "created_at").
		Values(userID, mediaFileID, tagName, source, time.Now())
	_, err = r.executeSQL(ctx, ins)
	return err
}

func (r *mediaFileTagRepository) UntagSong(ctx context.Context, mediaFileID, tagName string) error {
	userID := loggedUser(ctx).ID
	return r.delete(ctx, And{
		Eq{"user_id": userID},
		Eq{"media_file_id": mediaFileID},
		Eq{"tag_name": tagName},
	})
}

// bySourceIfSet adds a "source" equality condition when source is non-empty,
// leaving the base condition untouched otherwise - "" means "any source".
func bySourceIfSet(cond And, source string) And {
	if source == "" {
		return cond
	}
	return append(cond, Eq{"source": source})
}

// hasAggregateTagPermission gates the aggregate/browse operations (TagCounts, AllTagNames,
// SongIDsForTag) behind the admin-controlled ai_tags/my_tags features - these back the AI
// Genre/AI Mood/My Tags dashboards (and the Subsonic getAllUserTags/getAllMyTags family, the same
// capability via a different client). It deliberately does NOT gate TagSong/UntagSong/TagsForSong:
// those are single-song reads/writes used by the "Edit Tags" dialog and by the AI Auto-Tagging
// plugin's own "already tagged, skip it" idempotency check, which must keep working regardless of
// whether some other user's dashboard access is restricted. An empty/unrecognized source (no
// dashboard reads with one today) is never gated.
func (r *mediaFileTagRepository) hasAggregateTagPermission(ctx context.Context, source string) bool {
	switch source {
	case model.MediaFileTagSourceAI:
		return r.hasFeaturePermission(ctx, model.FeatureAITags)
	case model.MediaFileTagSourceUser:
		return r.hasFeaturePermission(ctx, model.FeatureMyTags)
	default:
		return true
	}
}

// aggregateOwnerCond is the ownership predicate for the aggregate/browse tag reads. AI-sourced
// tags are shared, admin-written data (Option B in FEATURE_ROADMAP.md): any admin's rows count as
// "the" shared AI tags, not just whoever happens to be logged in - that's what lets a permitted
// non-admin user see the same AI Genre/AI Mood data an admin does, rather than their own (empty)
// set. My-sourced (and any other/unspecified source) reads stay scoped to the caller, unchanged.
func aggregateOwnerCond(source, callerID string) Sqlizer {
	if source == model.MediaFileTagSourceAI {
		return Expr("user_id IN (SELECT id FROM user WHERE is_admin)")
	}
	return Eq{"user_id": callerID}
}

func (r *mediaFileTagRepository) TagsForSong(ctx context.Context, mediaFileID, source string) ([]string, error) {
	userID := loggedUser(ctx).ID
	cond := bySourceIfSet(And{Eq{"user_id": userID}, Eq{"media_file_id": mediaFileID}}, source)
	sel := r.newSelect(ctx).Columns("tag_name").
		Where(cond).
		OrderBy("tag_name")
	var res []string
	err := r.queryAllSlice(ctx, sel, &res)
	return res, err
}

func (r *mediaFileTagRepository) AllTagNames(ctx context.Context, source string) ([]string, error) {
	if !r.hasAggregateTagPermission(ctx, source) {
		return []string{}, nil
	}
	cond := bySourceIfSet(And{aggregateOwnerCond(source, loggedUser(ctx).ID)}, source)
	sel := r.newSelect(ctx).Distinct().Columns("tag_name").
		Where(cond).
		OrderBy("tag_name")
	var res []string
	err := r.queryAllSlice(ctx, sel, &res)
	return res, err
}

func (r *mediaFileTagRepository) SongIDsForTag(ctx context.Context, tagName, source string) ([]string, error) {
	if !r.hasAggregateTagPermission(ctx, source) {
		return []string{}, nil
	}
	cond := bySourceIfSet(And{aggregateOwnerCond(source, loggedUser(ctx).ID), Eq{"tag_name": tagName}}, source)
	// Only songs the caller can load, each once even when several admins tagged it, so that
	// counting and paging the result matches what it fetches.
	sel := r.newSelect(ctx).Distinct().Columns("media_file_id").
		Join("media_file mf ON mf.id = media_file_tag.media_file_id").
		Where(cond)
	sel = r.applyLibraryFilter(ctx, sel, "mf")
	var res []string
	err := r.queryAllSlice(ctx, sel, &res)
	return res, err
}

func (r *mediaFileTagRepository) TagCounts(ctx context.Context, source string) ([]model.TagCount, error) {
	if !r.hasAggregateTagPermission(ctx, source) {
		return []model.TagCount{}, nil
	}
	cond := bySourceIfSet(And{aggregateOwnerCond(source, loggedUser(ctx).ID)}, source)
	// Only count what the tag's page will show: songs that are still there, in libraries the user
	// can see. Albums follow the same at-least-half rule as albumUserTagFilter.
	tagged := Select("t.tag_name", "mf.id", "mf.album_id").Distinct().
		From("media_file_tag t").
		Join("media_file mf ON mf.id = t.media_file_id AND mf.missing = false").
		Where(cond)
	perAlbum := Select("tag_name", "album_id", "count(*) AS songs").
		FromSelect(r.applyLibraryFilter(ctx, tagged, "mf"), "tagged").
		GroupBy("tag_name", "album_id")
	sel := Select("p.tag_name", "sum(p.songs) AS count", "sum(2 * p.songs >= a.songs) AS album_count").
		FromSelect(perAlbum, "p").
		Join("(SELECT album_id, count(*) AS songs FROM media_file WHERE missing = false GROUP BY album_id) a " +
			"ON a.album_id = p.album_id").
		GroupBy("p.tag_name").
		OrderBy("p.tag_name")
	var res []model.TagCount
	err := r.queryAll(ctx, sel, &res)
	return res, err
}

var _ model.MediaFileTagRepository = (*mediaFileTagRepository)(nil)
