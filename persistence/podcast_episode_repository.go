package persistence

import (
	"context"
	"errors"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/deluan/rest"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/id"
	"github.com/pocketbase/dbx"
)

type podcastEpisodeRepository struct {
	sqlRepository
}

func NewPodcastEpisodeRepository(db dbx.Builder) model.PodcastEpisodeRepository {
	r := &podcastEpisodeRepository{}
	r.db = db
	r.tableName = "podcast_episode"
	r.registerModel(&model.PodcastEpisode{}, map[string]filterFunc{
		// Every column a REST filter can name is qualified with the table: episode queries are joined
		// with podcast_subscription (channel_id, id, created_at...) and annotation/bookmark, so a bare
		// name is "ambiguous column name" for non-admin users.
		"id":              qualifiedEqFilter("podcast_episode.id"),
		"title":           containsFilter("podcast_episode.title"),
		"channel_id":      qualifiedEqFilter("podcast_episode.channel_id"),
		"download_status": qualifiedEqFilter("podcast_episode.download_status"),
	})
	return r
}

// isPermitted gates writes to shared episode infrastructure (download status, file path) to
// admins and headless/system contexts - see the identical comment on
// podcastChannelRepository.isPermitted for why the invalidUserId exemption matters (the
// scheduled refresh/retention job's Put() calls would otherwise be silently rejected).
func (r *podcastEpisodeRepository) isPermitted(ctx context.Context) bool {
	user := loggedUser(ctx)
	return user.IsAdmin || user.ID == invalidUserId
}

// withPlayAnnotation left-joins the current user's annotation row, exposing
// play_count/play_date ("listened") and downloaded/downloaded_at (this user's own "in my
// downloaded list" flag - see model.PodcastEpisode.Downloaded) as one query. Doesn't reuse
// sqlRepository.withAnnotation, which also selects starred/rating/average_rating - podcast
// episodes have no average_rating column and don't support starring/rating (yet). Also composes
// in sqlRepository.withBookmark, so every read carries this user's own last-reported playback
// position (model.PodcastEpisode.BookmarkPosition) alongside the annotation columns.
func (r *podcastEpisodeRepository) withPlayAnnotation(ctx context.Context, sel SelectBuilder) SelectBuilder {
	sel = r.withBookmark(ctx, sel, "podcast_episode.id")
	userID := loggedUser(ctx).ID
	if userID == invalidUserId {
		return sel
	}
	return sel.
		LeftJoin("annotation on ("+
			"annotation.item_id = podcast_episode.id"+
			" AND annotation.item_type = 'podcast_episode'"+
			" AND annotation.user_id = '"+userID+"')").
		Columns("coalesce(play_count, 0) as play_count", "play_date",
			"coalesce(downloaded, false) as downloaded", "downloaded_at")
}

// scopeToSubscriptions restricts an episode query to channels the current user is subscribed to
// - admins and headless/system contexts see every episode regardless of subscription, mirroring
// podcastChannelRepository.selectChannel.
func (r *podcastEpisodeRepository) scopeToSubscriptions(ctx context.Context, sel SelectBuilder) SelectBuilder {
	user := loggedUser(ctx)
	if user.IsAdmin || user.ID == invalidUserId {
		return sel
	}
	return sel.Join("podcast_subscription ps on ps.channel_id = podcast_episode.channel_id and ps.user_id = ?", user.ID)
}

func (r *podcastEpisodeRepository) CountAll(ctx context.Context, options ...model.QueryOptions) (int64, error) {
	if !r.hasFeaturePermission(ctx, model.FeaturePodcasts) {
		return 0, nil
	}
	sql := r.scopeToSubscriptions(ctx, r.newSelect(ctx))
	return r.count(ctx, sql, options...)
}

func (r *podcastEpisodeRepository) Delete(ctx context.Context, ids ...string) error {
	if !r.isPermitted(ctx) {
		return rest.ErrPermissionDenied
	}
	return r.delete(ctx, Eq{"id": ids})
}

func (r *podcastEpisodeRepository) Get(ctx context.Context, id string) (*model.PodcastEpisode, error) {
	if !r.hasFeaturePermission(ctx, model.FeaturePodcasts) {
		return nil, model.ErrNotFound
	}
	sel := r.scopeToSubscriptions(ctx, r.withPlayAnnotation(ctx, r.newSelect(ctx).Where(Eq{"podcast_episode.id": id}).Columns("podcast_episode.*")))
	res := model.PodcastEpisode{}
	err := r.queryOne(ctx, sel, &res)
	return &res, err
}

func (r *podcastEpisodeRepository) GetAll(ctx context.Context, options ...model.QueryOptions) (model.PodcastEpisodes, error) {
	if !r.hasFeaturePermission(ctx, model.FeaturePodcasts) {
		return model.PodcastEpisodes{}, nil
	}
	sel := r.scopeToSubscriptions(ctx, r.withPlayAnnotation(ctx, r.newSelect(ctx, options...).Columns("podcast_episode.*")))
	res := model.PodcastEpisodes{}
	err := r.queryAll(ctx, sel, &res)
	return res, err
}

func (r *podcastEpisodeRepository) FindByGuid(ctx context.Context, channelID, guid string) (*model.PodcastEpisode, error) {
	sel := r.newSelect(ctx).Where(And{Eq{"channel_id": channelID}, Eq{"guid": guid}}).Columns("*")
	res := model.PodcastEpisode{}
	err := r.queryOne(ctx, sel, &res)
	return &res, err
}

func (r *podcastEpisodeRepository) GetNewest(ctx context.Context, count int) (model.PodcastEpisodes, error) {
	if !r.hasFeaturePermission(ctx, model.FeaturePodcasts) {
		return model.PodcastEpisodes{}, nil
	}
	sel := r.scopeToSubscriptions(ctx, r.withPlayAnnotation(ctx, r.newSelect(ctx).Columns("podcast_episode.*"))).
		OrderBy("publish_date desc").Limit(uint64(count))
	res := model.PodcastEpisodes{}
	err := r.queryAll(ctx, sel, &res)
	return res, err
}

func (r *podcastEpisodeRepository) Put(ctx context.Context, episode *model.PodcastEpisode, colsToUpdate ...string) error {
	if !r.isPermitted(ctx) {
		return rest.ErrPermissionDenied
	}

	episode.UpdatedAt = time.Now()
	if episode.ID == "" {
		episode.CreatedAt = time.Now()
		episode.ID = id.NewRandom()
	}
	if len(colsToUpdate) > 0 {
		colsToUpdate = append(colsToUpdate, "UpdatedAt")
	}
	_, err := r.put(ctx, episode.ID, episode, colsToUpdate...)
	return err
}

// ResetPlayCount clears the current user's play_count/play_date annotation for this episode,
// the explicit counterpart to sqlRepository.IncPlayCount (embedded via podcastEpisodeRepository).
func (r *podcastEpisodeRepository) ResetPlayCount(ctx context.Context, itemID string) error {
	return r.annUpsert(ctx, map[string]any{"play_count": 0, "play_date": nil}, itemID)
}

// GetBookmarks returns the current user's own bookmarked episodes, following the same
// generic-id-fetch-plus-typed-assembly pattern as mediaFileRepository.GetBookmarks.
func (r *podcastEpisodeRepository) GetBookmarks(ctx context.Context) (model.Bookmarks, error) {
	ids, err := r.bookmarkedItemIDs(ctx)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return model.Bookmarks{}, nil
	}
	episodes, err := r.GetAll(ctx, model.QueryOptions{Filters: Eq{"podcast_episode.id": ids}})
	if err != nil {
		return nil, err
	}
	byID, err := r.bookmarksByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	resp := make(model.Bookmarks, 0, len(episodes))
	for _, ep := range episodes {
		bmk, ok := byID[ep.ID]
		if !ok {
			continue
		}
		resp = append(resp, model.Bookmark{
			Comment:   bmk.Comment,
			Position:  bmk.Position,
			CreatedAt: bmk.CreatedAt,
			UpdatedAt: bmk.UpdatedAt,
			ChangedBy: bmk.ChangedBy,
			Item:      ep,
		})
	}
	return resp, nil
}

// SetDownloaded sets/clears userID's own "in my downloaded list" flag for the given episodes.
// Takes an explicit userID rather than reusing loggedUser(ctx) the way SetSkip/SetStar do,
// because the caller here is usually the background refresh job fanning downloads out to every
// subscriber according to their own policy, not a single logged-in user acting for themselves -
// see core/podcasts' download-policy fan-out. Does not touch the shared file on disk; that's
// podcast_episode.download_status, managed separately by the actual fetch/delete pipeline.
//
// Uses a real upsert (one statement per id) rather than sqlRepository.annUpsert's update-then-
// insert-if-zero-rows-matched approach, which only handles an all-or-nothing batch correctly -
// with multiple ids, some already having an annotation row and some not (routine for a batch of
// episodes) would leave the ones that already existed silently unupdated.
func (r *podcastEpisodeRepository) SetDownloaded(ctx context.Context, userID string, downloaded bool, ids ...string) error {
	var downloadedAt any
	if downloaded {
		downloadedAt = time.Now()
	}
	for _, itemID := range ids {
		_, err := r.executeSQL(ctx, Expr(
			"INSERT INTO annotation (user_id, item_id, item_type, downloaded, downloaded_at) "+
				"VALUES (?, ?, 'podcast_episode', ?, ?) "+
				"ON CONFLICT (user_id, item_id, item_type) DO UPDATE SET downloaded = excluded.downloaded, downloaded_at = excluded.downloaded_at",
			userID, itemID, downloaded, downloadedAt,
		))
		if err != nil {
			return err
		}
	}
	return nil
}

// GetDownloadedForUser returns userID's own downloaded episodes for the given channel, newest
// first - explicitly scoped by the passed-in userID (not loggedUser(ctx)), since the scheduled
// retention job runs against a system context with no single caller to derive that from.
func (r *podcastEpisodeRepository) GetDownloadedForUser(ctx context.Context, userID, channelID string) (model.PodcastEpisodes, error) {
	sel := r.newSelect(ctx).Columns("podcast_episode.*").
		Join("annotation on (annotation.item_id = podcast_episode.id and annotation.item_type = 'podcast_episode' and annotation.user_id = ?)", userID).
		Where(And{
			Eq{"podcast_episode.channel_id": channelID},
			Eq{"annotation.downloaded": true},
		}).
		OrderBy("podcast_episode.publish_date desc")
	res := model.PodcastEpisodes{}
	err := r.queryAll(ctx, sel, &res)
	return res, err
}

// AnyUserWantsDownload reports whether any user still has this episode flagged as downloaded -
// deliberately not scoped to the current user's own subscriptions (unlike Get/GetAll), since
// this decides whether the shared file can be deleted for everyone, not just the caller. Queries
// the annotation table directly rather than sqlRepository.exists, which is hardcoded to
// r.tableName ("podcast_episode") - the downloaded flag lives in annotation, not podcast_episode.
func (r *podcastEpisodeRepository) AnyUserWantsDownload(ctx context.Context, episodeID string) (bool, error) {
	sel := Select("count(*) as exist").From("annotation").Where(And{
		Eq{"item_id": episodeID},
		Eq{"item_type": "podcast_episode"},
		Eq{"downloaded": true},
	})
	var res struct{ Exist int64 }
	err := r.queryOne(ctx, sel, &res)
	return res.Exist > 0, err
}

func (r *podcastEpisodeRepository) Count(ctx context.Context, options ...rest.QueryOptions) (int64, error) {
	return r.CountAll(ctx, r.parseRestOptions(ctx, options...))
}

func (r *podcastEpisodeRepository) Read(ctx context.Context, id string) (*model.PodcastEpisode, error) {
	return r.Get(ctx, id)
}

func (r *podcastEpisodeRepository) ReadAll(ctx context.Context, options ...rest.QueryOptions) ([]model.PodcastEpisode, error) {
	return r.GetAll(ctx, r.parseRestOptions(ctx, options...))
}

func (r *podcastEpisodeRepository) Save(ctx context.Context, t *model.PodcastEpisode) (string, error) {
	if !r.isPermitted(ctx) {
		return "", rest.ErrPermissionDenied
	}
	err := r.Put(ctx, t)
	if errors.Is(err, model.ErrNotFound) {
		return "", rest.ErrNotFound
	}
	return t.ID, err
}

func (r *podcastEpisodeRepository) Update(ctx context.Context, id string, t model.PodcastEpisode, cols ...string) error {
	t.ID = id
	if !r.isPermitted(ctx) {
		return rest.ErrPermissionDenied
	}
	err := r.Put(ctx, &t)
	if errors.Is(err, model.ErrNotFound) {
		return rest.ErrNotFound
	}
	return err
}

var _ model.PodcastEpisodeRepository = (*podcastEpisodeRepository)(nil)
var _ rest.Repository[model.PodcastEpisode] = (*podcastEpisodeRepository)(nil)
var _ rest.Persistable[model.PodcastEpisode] = (*podcastEpisodeRepository)(nil)
