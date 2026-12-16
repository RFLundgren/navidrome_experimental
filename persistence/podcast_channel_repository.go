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

type podcastChannelRepository struct {
	sqlRepository
}

type dbPodcastChannel struct {
	*model.PodcastChannel `structs:",flatten"`
	SubID                 string     `structs:"-" db:"sub_id"`
	SubDownloadPolicy     string     `structs:"-" db:"sub_download_policy"`
	SubRetentionCount     int        `structs:"-" db:"sub_retention_count"`
	SubRetentionDays      int        `structs:"-" db:"sub_retention_days"`
	SubMaxStorageMB       int        `structs:"-" db:"sub_max_storage_mb"`
	SubCreatedAt          *time.Time `structs:"-" db:"sub_created_at"`
	SubUpdatedAt          *time.Time `structs:"-" db:"sub_updated_at"`
}

func (c *dbPodcastChannel) PostScan() error {
	if c.SubID == "" {
		return nil
	}
	c.Subscription = &model.PodcastSubscription{
		ID:             c.SubID,
		ChannelID:      c.ID,
		DownloadPolicy: model.PodcastDownloadPolicy(c.SubDownloadPolicy),
		RetentionCount: c.SubRetentionCount,
		RetentionDays:  c.SubRetentionDays,
		MaxStorageMB:   c.SubMaxStorageMB,
	}
	if c.SubCreatedAt != nil {
		c.Subscription.CreatedAt = *c.SubCreatedAt
	}
	if c.SubUpdatedAt != nil {
		c.Subscription.UpdatedAt = *c.SubUpdatedAt
	}
	return nil
}

type dbPodcastChannels []dbPodcastChannel

func (cs dbPodcastChannels) toModels() model.PodcastChannels {
	res := make(model.PodcastChannels, len(cs))
	for i := range cs {
		res[i] = *cs[i].PodcastChannel
	}
	return res
}

func NewPodcastChannelRepository(db dbx.Builder) model.PodcastChannelRepository {
	r := &podcastChannelRepository{}
	r.db = db
	r.tableName = "podcast_channel"
	r.registerModel(&model.PodcastChannel{}, map[string]filterFunc{
		// selectChannel always joins podcast_subscription, which has its own id/created_at/updated_at,
		// so filters must name the table or SQLite reports "ambiguous column name".
		"id":     qualifiedEqFilter("podcast_channel.id"),
		"title":  containsFilter("podcast_channel.title"),
		"status": qualifiedEqFilter("podcast_channel.status"),
	})
	return r
}

// isPermitted gates writes to shared channel infrastructure (feed metadata, refresh state) to
// admins - and to headless/system contexts (invalidUserId), matching the convention every other
// repository in this fork uses for background jobs with no logged-in user (see
// sqlRepository.applyLibraryFilter's admin/invalidUserId bypass). Without that exemption, the
// scheduled podcast refresh job (cmd/root.go's cron callback, which never attaches a user to its
// context) would have every Put() silently rejected with ErrPermissionDenied - new episodes
// discovered by the automatic refresh could never actually be saved. It also lets
// core/podcasts.Unsubscribe delete a now-subscriber-less shared channel on behalf of whichever
// regular user happened to be the last one to unsubscribe, by performing that specific cleanup
// step against a system-context repository instance rather than the requester's own.
func (r *podcastChannelRepository) isPermitted(ctx context.Context) bool {
	user := loggedUser(ctx)
	return user.IsAdmin || user.ID == invalidUserId
}

// selectChannel scopes the channel list to the current user's own subscriptions - admins (and
// headless/system contexts) see every channel regardless of whether they're personally
// subscribed, for management purposes. The caller's own subscription (if any) is always
// left-joined in and exposed via PodcastChannel.Subscription, even for an unrestricted caller.
func (r *podcastChannelRepository) selectChannel(ctx context.Context, options ...model.QueryOptions) SelectBuilder {
	user := loggedUser(ctx)
	userID := user.ID
	// sub_id/sub_download_policy/the retention & storage counts are non-nullable Go types (see
	// dbPodcastChannel), but the left join below legitimately has no matching row whenever the
	// caller has no subscription to this channel (e.g. every adminContext-driven read, which
	// joins against an empty/sentinel user id that no real subscription row ever has) - without
	// the COALESCE, that NULL fails to scan into those columns instead of leaving SubID empty the
	// way PostScan expects.
	sql := r.newSelect(ctx, options...).Columns("podcast_channel.*",
		"coalesce(ps.id, '') as sub_id", "coalesce(ps.download_policy, '') as sub_download_policy",
		"coalesce(ps.retention_count, 0) as sub_retention_count", "coalesce(ps.retention_days, 0) as sub_retention_days",
		"coalesce(ps.max_storage_mb, 0) as sub_max_storage_mb", "ps.created_at as sub_created_at", "ps.updated_at as sub_updated_at",
	)
	if user.IsAdmin || userID == invalidUserId {
		return sql.LeftJoin("podcast_subscription ps on ps.channel_id = podcast_channel.id and ps.user_id = ?", userID)
	}
	return sql.Join("podcast_subscription ps on ps.channel_id = podcast_channel.id and ps.user_id = ?", userID)
}

func (r *podcastChannelRepository) CountAll(ctx context.Context, options ...model.QueryOptions) (int64, error) {
	if !r.hasFeaturePermission(ctx, model.FeaturePodcasts) {
		return 0, nil
	}
	user := loggedUser(ctx)
	sql := r.newSelect(ctx)
	if !user.IsAdmin && user.ID != invalidUserId {
		sql = sql.Join("podcast_subscription ps on ps.channel_id = podcast_channel.id and ps.user_id = ?", user.ID)
	}
	return r.count(ctx, sql, options...)
}

func (r *podcastChannelRepository) Delete(ctx context.Context, ids ...string) error {
	if !r.isPermitted(ctx) {
		return rest.ErrPermissionDenied
	}
	return r.delete(ctx, Eq{"id": ids})
}

func (r *podcastChannelRepository) Get(ctx context.Context, id string) (*model.PodcastChannel, error) {
	if !r.hasFeaturePermission(ctx, model.FeaturePodcasts) {
		return nil, model.ErrNotFound
	}
	sel := r.selectChannel(ctx).Where(Eq{"podcast_channel.id": id})
	var res dbPodcastChannel
	err := r.queryOne(ctx, sel, &res)
	if err != nil {
		return nil, err
	}
	return res.PodcastChannel, nil
}

func (r *podcastChannelRepository) GetAll(ctx context.Context, options ...model.QueryOptions) (model.PodcastChannels, error) {
	if !r.hasFeaturePermission(ctx, model.FeaturePodcasts) {
		return model.PodcastChannels{}, nil
	}
	sel := r.selectChannel(ctx, options...)
	var res dbPodcastChannels
	err := r.queryAll(ctx, sel, &res)
	if err != nil {
		return nil, err
	}
	return res.toModels(), nil
}

func (r *podcastChannelRepository) GetWithEpisodes(ctx context.Context, id string) (*model.PodcastChannel, error) {
	channel, err := r.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	episodeRepo := NewPodcastEpisodeRepository(r.db)
	episodes, err := episodeRepo.GetAll(ctx, model.QueryOptions{
		Filters: Eq{"podcast_episode.channel_id": id},
		Sort:    "publish_date",
		Order:   "desc",
	})
	if err != nil {
		return nil, err
	}
	channel.Episodes = episodes
	return channel, nil
}

func (r *podcastChannelRepository) FindByUrl(ctx context.Context, url string) (*model.PodcastChannel, error) {
	sel := r.selectChannel(ctx).Where(Eq{"podcast_channel.url": url})
	var res dbPodcastChannel
	err := r.queryOne(ctx, sel, &res)
	if err != nil {
		return nil, err
	}
	return res.PodcastChannel, nil
}

func (r *podcastChannelRepository) Put(ctx context.Context, channel *model.PodcastChannel, colsToUpdate ...string) error {
	if !r.isPermitted(ctx) {
		return rest.ErrPermissionDenied
	}

	channel.UpdatedAt = time.Now()
	if channel.ID == "" {
		channel.CreatedAt = time.Now()
		channel.ID = id.NewRandom()
	}
	if len(colsToUpdate) > 0 {
		colsToUpdate = append(colsToUpdate, "UpdatedAt")
	}
	_, err := r.put(ctx, channel.ID, channel, colsToUpdate...)
	return err
}

func (r *podcastChannelRepository) Count(ctx context.Context, options ...rest.QueryOptions) (int64, error) {
	return r.CountAll(ctx, r.parseRestOptions(ctx, options...))
}

func (r *podcastChannelRepository) Read(ctx context.Context, id string) (*model.PodcastChannel, error) {
	return r.Get(ctx, id)
}

func (r *podcastChannelRepository) ReadAll(ctx context.Context, options ...rest.QueryOptions) ([]model.PodcastChannel, error) {
	return r.GetAll(ctx, r.parseRestOptions(ctx, options...))
}

func (r *podcastChannelRepository) Save(ctx context.Context, t *model.PodcastChannel) (string, error) {
	if !r.isPermitted(ctx) {
		return "", rest.ErrPermissionDenied
	}
	err := r.Put(ctx, t)
	if errors.Is(err, model.ErrNotFound) {
		return "", rest.ErrNotFound
	}
	return t.ID, err
}

func (r *podcastChannelRepository) Update(ctx context.Context, id string, t model.PodcastChannel, cols ...string) error {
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

var _ model.PodcastChannelRepository = (*podcastChannelRepository)(nil)
var _ rest.Repository[model.PodcastChannel] = (*podcastChannelRepository)(nil)
var _ rest.Persistable[model.PodcastChannel] = (*podcastChannelRepository)(nil)
