package subsonic

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/core/scrobbler"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/server/events"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	"github.com/navidrome/navidrome/utils/random"
	"github.com/navidrome/navidrome/utils/req"
	"github.com/navidrome/navidrome/utils/slice"
)

// maxRating is the highest value accepted by the Subsonic spec for setRating. 0 clears the rating.
const maxRating = 5

func (api *Router) SetRating(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	id, err := p.String("id")
	if err != nil {
		return nil, err
	}
	rating64, err := p.Int64("rating")
	if err != nil {
		return nil, err
	}
	// Out-of-range values would otherwise land in average_rating, which every user sees.
	// Check before narrowing to int, so a value like 4294967296 cannot wrap into range on 32-bit builds.
	if rating64 < 0 || rating64 > maxRating {
		return nil, newError(responses.ErrorGeneric, "Invalid rating: %d. Must be between 0 and %d", rating64, maxRating)
	}
	rating := int(rating64)

	log.Debug(r, "Setting rating", "rating", rating, "id", id)
	err = api.setRating(r.Context(), id, rating)
	if err != nil {
		log.Error(r, err)
		return nil, err
	}

	return newResponse(), nil
}

func (api *Router) setRating(ctx context.Context, id string, rating int) error {
	var repo model.AnnotatedRepository
	var resource string

	entity, err := model.GetEntityByID(ctx, api.ds, id)
	if err != nil {
		return err
	}
	switch entity.(type) {
	case *model.Artist:
		repo = api.ds.Artist()
		resource = "artist"
	case *model.Album:
		repo = api.ds.Album()
		resource = "album"
	case *model.Playlist:
		repo = api.ds.Playlist()
		resource = "playlist"
	default:
		repo = api.ds.MediaFile()
		resource = "song"
	}
	err = repo.SetRating(ctx, rating, id)
	if err != nil {
		return err
	}
	event := &events.RefreshResource{}
	api.broker.SendMessage(ctx, event.With(resource, id))
	return nil
}

func (api *Router) Star(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	ids := p.Strings("id")
	albumIds := p.Strings("albumId")
	artistIds := p.Strings("artistId")
	if len(ids)+len(albumIds)+len(artistIds) == 0 {
		return nil, newError(responses.ErrorMissingParameter, "Required id parameter is missing")
	}
	ids = append(ids, albumIds...)
	ids = append(ids, artistIds...)

	err := api.setStar(r.Context(), true, ids...)
	if err != nil {
		return nil, err
	}

	return newResponse(), nil
}

func (api *Router) Unstar(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	ids := p.Strings("id")
	albumIds := p.Strings("albumId")
	artistIds := p.Strings("artistId")
	if len(ids)+len(albumIds)+len(artistIds) == 0 {
		return nil, newError(responses.ErrorMissingParameter, "Required id parameter is missing")
	}
	ids = append(ids, albumIds...)
	ids = append(ids, artistIds...)

	err := api.setStar(r.Context(), false, ids...)
	if err != nil {
		return nil, err
	}

	return newResponse(), nil
}

func (api *Router) setStar(ctx context.Context, star bool, ids ...string) error {
	if len(ids) == 0 {
		log.Warn(ctx, "Cannot star/unstar an empty list of ids")
		return nil
	}
	log.Debug(ctx, "Changing starred", "ids", ids, "starred", star)
	err := api.ds.WithTxImmediate(func(tx model.DataStore) error {
		event := &events.RefreshResource{}
		changed := false
		for _, id := range ids {
			var repo model.AnnotatedRepository
			var resource string
			entity, err := model.GetEntityByID(ctx, tx, id)
			if err != nil {
				if !errors.Is(err, model.ErrNotFound) {
					return err
				}
				log.Warn(ctx, "Cannot star/unstar unknown id, skipping", "id", id)
				continue
			}
			switch entity.(type) {
			case *model.Artist:
				repo = tx.Artist()
				resource = "artist"
			case *model.Album:
				repo = tx.Album()
				resource = "album"
			case *model.Playlist:
				repo = tx.Playlist()
				resource = "playlist"
			default:
				repo = tx.MediaFile()
				resource = "song"
			}
			if err := repo.SetStar(ctx, star, id); err != nil {
				return err
			}
			event = event.With(resource, id)
			changed = true
		}
		// Skip the broadcast when nothing changed: an empty RefreshResource
		// serializes as a "{*:*}" wildcard, forcing every client to refresh.
		if changed {
			api.broker.SendMessage(ctx, event)
		}
		return nil
	})
	if err != nil {
		log.Error(ctx, err)
		return err
	}
	return nil
}

func (api *Router) Skip(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	ids := p.Strings("id")
	if len(ids) == 0 {
		return nil, newError(responses.ErrorMissingParameter, "Required id parameter is missing")
	}

	err := api.setSkip(r.Context(), true, ids...)
	if err != nil {
		return nil, err
	}

	return newResponse(), nil
}

func (api *Router) Unskip(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	ids := p.Strings("id")
	if len(ids) == 0 {
		return nil, newError(responses.ErrorMissingParameter, "Required id parameter is missing")
	}

	err := api.setSkip(r.Context(), false, ids...)
	if err != nil {
		return nil, err
	}

	return newResponse(), nil
}

func (api *Router) setSkip(ctx context.Context, skip bool, ids ...string) error {
	log.Debug(ctx, "Changing skipped", "ids", ids, "skipped", skip)
	event := &events.RefreshResource{}
	err := api.ds.WithTxImmediate(func(tx model.DataStore) error {
		for _, id := range ids {
			err := tx.MediaFile().SetSkip(ctx, skip, id)
			if err != nil {
				return err
			}
			event = event.With("song", id)
		}
		api.broker.SendMessage(ctx, event)
		return nil
	})
	if err != nil {
		log.Error(ctx, err)
		return err
	}
	return nil
}

func (api *Router) SetUserTag(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	id, err := p.String("id")
	if err != nil {
		return nil, err
	}
	tag, err := p.String("tag")
	if err != nil {
		return nil, err
	}

	log.Debug(r, "Setting user tag", "id", id, "tag", tag)
	// Subsonic's *UserTag* family is only ever called by the AI Auto-Tagging
	// plugin (there's no human-facing UI on this API surface) - hardcoding
	// the source here means that plugin needs no changes at all.
	err = api.ds.MediaFileTag().TagSong(r.Context(), id, tag, model.MediaFileTagSourceAI)
	if err != nil {
		log.Error(r, err)
		return nil, err
	}

	return newResponse(), nil
}

func (api *Router) RemoveUserTag(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	id, err := p.String("id")
	if err != nil {
		return nil, err
	}
	tag, err := p.String("tag")
	if err != nil {
		return nil, err
	}

	log.Debug(r, "Removing user tag", "id", id, "tag", tag)
	err = api.ds.MediaFileTag().UntagSong(r.Context(), id, tag)
	if err != nil {
		log.Error(r, err)
		return nil, err
	}

	return newResponse(), nil
}

func (api *Router) GetUserTags(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	id, err := p.String("id")
	if err != nil {
		return nil, err
	}

	// AI-only: this is what AI Auto-Tagging's "already tagged, skip it" scan
	// check relies on. If it also saw a human's manually-added My Tag here,
	// a track a person tagged before AI ever ran would be wrongly skipped.
	tags, err := api.ds.MediaFileTag().TagsForSong(r.Context(), id, model.MediaFileTagSourceAI)
	if err != nil {
		log.Error(r, err)
		return nil, err
	}

	res := newResponse()
	res.UserTags = &responses.UserTags{Tag: tags}
	return res, nil
}

// GetAllUserTags returns every distinct AI-written tag name the caller has
// applied to any song, for callers (e.g. plugins) that need to discover what
// tags exist without scanning the whole library.
func (api *Router) GetAllUserTags(r *http.Request) (*responses.Subsonic, error) {
	tags, err := api.ds.MediaFileTag().AllTagNames(r.Context(), model.MediaFileTagSourceAI)
	if err != nil {
		log.Error(r, err)
		return nil, err
	}

	res := newResponse()
	res.UserTags = &responses.UserTags{Tag: tags}
	if req.Params(r).BoolOr("withCounts", false) {
		counts, err := api.tagCounts(r, model.MediaFileTagSourceAI)
		if err != nil {
			return nil, err
		}
		res.UserTagCounts = counts
	}
	return res, nil
}

// tagCounts loads the song and album counts for every tag of the given source, for the
// withCounts option of getAllUserTags and getAllMyTags.
func (api *Router) tagCounts(r *http.Request, source string) (*responses.TagCounts, error) {
	counts, err := api.ds.MediaFileTag().TagCounts(r.Context(), source)
	if err != nil {
		log.Error(r, err)
		return nil, err
	}
	out := make(responses.Array[responses.TagCount], len(counts))
	for i, c := range counts {
		out[i] = responses.TagCount{Name: c.TagName, SongCount: int32(c.Count), AlbumCount: int32(c.AlbumCount)}
	}
	return &responses.TagCounts{Tag: out}, nil
}

// GetSongsByUserTag returns the songs the caller has tagged (via AI Auto-
// Tagging) with the given tag name, with full metadata - avoids requiring a
// separate getSong.view call per matching track.
//
// Without further parameters it returns every match. count, offset and random
// ask for part of them, and add totalCount, the number of matches, to the response:
// random=true samples the matches, otherwise they are paged in ID order.
func (api *Router) GetSongsByUserTag(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	tag, err := p.String("tag")
	if err != nil {
		return nil, err
	}

	ctx := r.Context()
	ids, err := api.ds.MediaFileTag().SongIDsForTag(ctx, tag, model.MediaFileTagSourceAI)
	if err != nil {
		log.Error(r, err)
		return nil, err
	}

	result := &responses.SongsByTag{}
	query := r.URL.Query()
	partial := query.Has("count") || query.Has("offset") || query.Has("random")
	if partial {
		total := int32(len(ids))
		result.TotalCount = &total
		if p.BoolOr("random", false) {
			for i := len(ids) - 1; i > 0; i-- {
				j := int(random.Int64N(i + 1))
				ids[i], ids[j] = ids[j], ids[i]
			}
		} else {
			slices.Sort(ids)
		}
		ids = ids[min(max(p.IntOr("offset", 0), 0), len(ids)):]
		if count := p.IntOr("count", -1); count >= 0 {
			ids = ids[:min(count, len(ids))]
		}
	}

	res := newResponse()
	res.SongsByUserTag = result
	if len(ids) == 0 {
		return res, nil
	}

	mfs, err := api.songsByID(ctx, ids)
	if err != nil {
		log.Error(r, err)
		return nil, err
	}
	if partial {
		// The database returns songs in its own order; put them back in the requested one.
		position := make(map[string]int, len(ids))
		for i, id := range ids {
			position[id] = i
		}
		slices.SortFunc(mfs, func(a, b model.MediaFile) int { return cmp.Compare(position[a.ID], position[b.ID]) })
	}

	result.Songs = slice.MapWithArg(mfs, ctx, childFromMediaFile)
	return res, nil
}

// songIDBatchSize keeps each IN (...) list below SQLite's limit of 32766 bound variables.
var songIDBatchSize = 30_000

// songsByID loads the songs with the given IDs, in as many queries as SQLite needs.
func (api *Router) songsByID(ctx context.Context, ids []string) (model.MediaFiles, error) {
	var mfs model.MediaFiles
	for batch := range slices.Chunk(ids, songIDBatchSize) {
		found, err := api.ds.MediaFile().GetAll(ctx, model.QueryOptions{Filters: Eq{"media_file.id": batch}})
		if err != nil {
			return nil, err
		}
		mfs = append(mfs, found...)
	}
	return mfs, nil
}

// GetAllMyTags returns every distinct tag name the caller has hand-applied
// themselves (source=user - the native REST /mediaFileTag "My Tags" feature),
// so a client like Cirque can read them over Subsonic the same way it already
// reads the AI-only UserTag family, without either family ever mixing with
// the other.
func (api *Router) GetAllMyTags(r *http.Request) (*responses.Subsonic, error) {
	tags, err := api.ds.MediaFileTag().AllTagNames(r.Context(), model.MediaFileTagSourceUser)
	if err != nil {
		log.Error(r, err)
		return nil, err
	}

	res := newResponse()
	res.MyTags = &responses.UserTags{Tag: tags}
	if req.Params(r).BoolOr("withCounts", false) {
		counts, err := api.tagCounts(r, model.MediaFileTagSourceUser)
		if err != nil {
			return nil, err
		}
		res.MyTagCounts = counts
	}
	return res, nil
}

// GetSongsByMyTag returns every song the caller has hand-tagged (source=user)
// with the given tag name, with full metadata - the My Tags counterpart to
// GetSongsByUserTag.
func (api *Router) GetSongsByMyTag(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	tag, err := p.String("tag")
	if err != nil {
		return nil, err
	}

	ctx := r.Context()
	ids, err := api.ds.MediaFileTag().SongIDsForTag(ctx, tag, model.MediaFileTagSourceUser)
	if err != nil {
		log.Error(r, err)
		return nil, err
	}

	res := newResponse()
	if len(ids) == 0 {
		res.SongsByMyTag = &responses.Songs{}
		return res, nil
	}

	mfs, err := api.ds.MediaFile().GetAll(ctx, model.QueryOptions{Filters: Eq{"media_file.id": ids}})
	if err != nil {
		log.Error(r, err)
		return nil, err
	}

	res.SongsByMyTag = &responses.Songs{Songs: slice.MapWithArg(mfs, ctx, childFromMediaFile)}
	return res, nil
}

func (api *Router) Scrobble(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	ids := p.Strings("id")
	if len(ids) == 0 {
		return nil, newError(responses.ErrorMissingParameter, "missing parameter: 'id'")
	}
	times, _ := p.Times("time")
	if len(times) > 0 && len(times) != len(ids) {
		return nil, newError(responses.ErrorGeneric, "Wrong number of timestamps: %d, should be %d", len(times), len(ids))
	}
	submission := p.BoolOr("submission", true)
	position := p.IntOr("position", 0)

	source := r.URL.Query().Get("nd_source")
	if source == "" {
		source = p.StringOr("source", "")
	}
	if !validCirqueSource(source) {
		source = ""
	}
	origin := p.StringOr("origin", "")
	playbackMode := p.StringOr("playbackMode", "")

	ctx := r.Context()
	log.Info(ctx, "Cirque source attribution", "nd_source", source, "path", r.URL.Path) // TODO: remove after verification

	if submission {
		err := api.scrobblerSubmit(ctx, ids, times, source, origin, playbackMode)
		if err != nil {
			log.Error(ctx, "Error registering scrobbles", "ids", ids, "times", times, err)
		}
	} else {
		if len(ids) > 1 {
			log.Warn(ctx, "Multiple ids sent to a nowPlaying notification, only the first one will be used", "ids", ids)
		}
		err := api.scrobblerNowPlaying(ctx, ids[0], position, source, origin, playbackMode)
		if err != nil {
			log.Error(ctx, "Error setting NowPlaying", "id", ids[0], err)
		}
	}

	return newResponse(), nil
}

func (api *Router) scrobblerSubmit(ctx context.Context, ids []string, times []time.Time, source, origin, playbackMode string) error {
	var submissions []scrobbler.Submission
	log.Debug(ctx, "Scrobbling tracks", "ids", ids, "times", times)
	for i, id := range ids {
		var t time.Time
		if len(times) > 0 {
			t = times[i]
		} else {
			t = time.Now()
		}

		// A client can also report podcast episode plays here, e.g. queued plays of a downloaded
		// episode heard offline. Songs are looked up first, as they are by far the most common.
		if _, err := api.ds.MediaFile().Get(ctx, id); err != nil {
			if episode, err := api.ds.PodcastEpisode().Get(ctx, id); err == nil {
				api.scrobblePodcastEpisode(ctx, source, *episode, t)
				continue
			}
		}

		submissions = append(submissions, scrobbler.Submission{
			TrackID:      id,
			Timestamp:    t,
			Source:       source,
			Origin:       origin,
			PlaybackMode: playbackMode,
		})
	}

	if len(submissions) == 0 {
		return nil
	}
	return api.scrobbler.Submit(ctx, submissions)
}

// scrobblePodcastEpisode marks an episode as played from a scrobble.view submission. As with the
// position reports in recordEpisodePosition, only the first play counts, so a client that sends
// both is not counted twice.
func (api *Router) scrobblePodcastEpisode(ctx context.Context, source string, episode model.PodcastEpisode, ts time.Time) {
	if episode.IsListened() {
		return
	}
	if err := api.ds.PodcastEpisode().IncPlayCount(ctx, episode.ID, ts); err != nil {
		log.Warn(ctx, "Error recording podcast episode play", "id", episode.ID, err)
		return
	}
	api.notifyPodcastPlayed(ctx, source, episode)
}

func (api *Router) scrobblerNowPlaying(ctx context.Context, trackId string, position int, source, origin, playbackMode string) error {
	mf, err := api.ds.MediaFile().Get(ctx, trackId)
	if err != nil {
		return err
	}
	if mf == nil {
		return fmt.Errorf(`ID "%s" not found`, trackId)
	}

	player, _ := request.PlayerFrom(ctx)
	username, _ := request.UsernameFrom(ctx)
	client, _ := request.ClientFrom(ctx)
	clientId, ok := request.ClientUniqueIdFrom(ctx)
	if !ok {
		clientId = player.ID
	}

	log.Info(ctx, "Now Playing", "title", mf.Title, "artist", mf.Artist, "user", username, "player", player.Name, "position", position)
	return api.scrobbler.ReportPlayback(ctx, scrobbler.ReportPlaybackParams{
		MediaId:      trackId,
		PositionMs:   int64(position) * 1000,
		State:        scrobbler.StatePlaying,
		PlaybackRate: 1.0,
		ClientId:     clientId,
		ClientName:   client,
		Source:       source,
		Origin:       origin,
		PlaybackMode: playbackMode,
	})
}

func (api *Router) ReportPlayback(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	mediaId, err := p.String("mediaId")
	if err != nil {
		return nil, err
	}
	mediaType, err := p.String("mediaType")
	if err != nil {
		return nil, err
	}
	positionMs, err := p.Int64("positionMs")
	if err != nil {
		return nil, err
	}
	if positionMs < 0 {
		return nil, newError(responses.ErrorGeneric, "positionMs must be non-negative")
	}
	state, err := p.String("state")
	if err != nil {
		return nil, err
	}

	if !scrobbler.ValidStates[state] {
		return nil, newError(responses.ErrorGeneric, "Invalid state: %s", state)
	}

	playbackRate := p.Float64Or("playbackRate", 1.0)
	if math.IsNaN(playbackRate) || math.IsInf(playbackRate, 0) || playbackRate <= 0 {
		return nil, newError(responses.ErrorGeneric, "playbackRate must be a finite positive number")
	}
	ignoreScrobble := p.BoolOr("ignoreScrobble", false)

	source := p.StringOr("source", "")
	origin := p.StringOr("origin", "")
	playbackMode := p.StringOr("playbackMode", "")

	ctx := r.Context()
	if mediaType != "song" {
		log.Warn(ctx, "reportPlayback received unsupported mediaType", "mediaType", mediaType, "mediaId", mediaId)
	}

	player, _ := request.PlayerFrom(ctx)
	client, _ := request.ClientFrom(ctx)
	clientId, ok := request.ClientUniqueIdFrom(ctx)
	if !ok {
		clientId = player.ID
	}

	err = api.scrobbler.ReportPlayback(ctx, scrobbler.ReportPlaybackParams{
		MediaId:        mediaId,
		PositionMs:     positionMs,
		State:          state,
		PlaybackRate:   playbackRate,
		IgnoreScrobble: ignoreScrobble,
		ClientId:       clientId,
		ClientName:     client,
		Source:         source,
		Origin:         origin,
		PlaybackMode:   playbackMode,
	})
	if err != nil {
		log.Error(ctx, "Error in ReportPlayback", "mediaId", mediaId, "state", state, err)
		return nil, err
	}

	return newResponse(), nil
}
