package playlists

import (
	"context"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/Masterminds/squirrel"
	"github.com/bmatcuk/doublestar/v4"
	"github.com/deluan/rest"
	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/consts"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
)

// MaxTracksPerRequest is how many tracks one API request may add or set; 0 means no limit.
// Native album, artist and disc ids are not counted: their expansion is bounded by the library size.
func MaxTracksPerRequest() int {
	return max(conf.Server().DevMaxPlaylistTracksPerRequest, 0)
}

// TooManyTracks reports whether n tracks exceed MaxTracksPerRequest.
func TooManyTracks(n int) bool {
	limit := MaxTracksPerRequest()
	return limit > 0 && n > limit
}

// MaxRequestBytes is a body limit that grows with MaxTracksPerRequest, so raising the track limit is not undone by a 413.
// It never goes below floor, and there is no limit when the track limit is 0.
func MaxRequestBytes(floor, perTrack int64) int64 {
	tracks := MaxTracksPerRequest()
	if tracks == 0 {
		return math.MaxInt64
	}
	return max(floor, int64(tracks)*perTrack)
}

type Playlists interface {
	// Reads
	GetAll(ctx context.Context, options ...model.QueryOptions) (model.Playlists, error)
	Get(ctx context.Context, id string) (*model.Playlist, error)
	GetWithTracks(ctx context.Context, id string) (*model.Playlist, error)
	Tracks(ctx context.Context, id string) (model.PlaylistTrackRepository, error)
	GetPlaylists(ctx context.Context, mediaFileId string) (model.Playlists, error)

	// Mutations
	Create(ctx context.Context, playlistId string, name string, ids []string) (string, error)
	Delete(ctx context.Context, id string) error
	Update(ctx context.Context, playlistID string, name *string, comment *string, public *bool, idsToAdd []string, idxToRemove []int) error
	// SetGroup moves a playlist to a group ("" removes it from its group).
	SetGroup(ctx context.Context, playlistID string, group string) error

	// Track management
	AddTracks(ctx context.Context, playlistID string, ids []string) (int, error)
	InsertTracks(ctx context.Context, playlistID string, ids []string, pos int) (int, error)
	AddAlbums(ctx context.Context, playlistID string, albumIds []string) (int, error)
	AddArtists(ctx context.Context, playlistID string, artistIds []string) (int, error)
	AddDiscs(ctx context.Context, playlistID string, discs []model.DiscID) (int, error)
	RemoveTracks(ctx context.Context, playlistID string, trackIds []string) error
	ReorderTrack(ctx context.Context, playlistID string, pos int, newPos int) error

	// Cover art
	SetImage(ctx context.Context, playlistID string, reader io.Reader, ext string) error
	RemoveImage(ctx context.Context, playlistID string) error

	// Import
	ImportFile(ctx context.Context, absolutePath string, sync bool) (*model.Playlist, error)
	ImportFromFolder(ctx context.Context, folder *model.Folder, filename string) (*model.Playlist, error)
	ImportM3U(ctx context.Context, reader io.Reader) (*model.Playlist, error)

	// Sync
	SyncPhysicalFolderPlaylists(ctx context.Context) (int, error)

	// REST adapters
	Repository() rest.Repository[model.Playlist]
	TracksRepository(ctx context.Context, playlistId string, refreshSmartPlaylist bool) rest.Repository[model.PlaylistTrack]
}

// ImageUploadService is a local interface satisfied by artwork.Uploader.
// Defined here to avoid an import cycle between core/artwork and core/playlists.
type ImageUploadService interface {
	SetImage(ctx context.Context, entityType string, entityID string, name string, oldPath string, reader io.Reader, ext string) (filename string, err error)
	RemoveImage(ctx context.Context, path string) error
	EnqueueArtwork(ctx context.Context, entityType, entityID string)
}

type playlists struct {
	ds        model.DataStore
	imgUpload ImageUploadService
	repo      *playlistRepositoryWrapper
}

func NewPlaylists(ds model.DataStore, imgUpload ImageUploadService) Playlists {
	s := &playlists{ds: ds, imgUpload: imgUpload}
	s.repo = &playlistRepositoryWrapper{PlaylistRepository: ds.Playlist(), service: s}
	return s
}

func InPath(folder model.Folder) bool {
	if conf.Server().PlaylistsPath == "" {
		return true
	}
	rel, _ := filepath.Rel(folder.LibraryPath, folder.AbsolutePath())
	for path := range strings.SplitSeq(conf.Server().PlaylistsPath, string(filepath.ListSeparator)) {
		if match, _ := doublestar.Match(path, rel); match {
			return true
		}
	}
	return false
}

// --- Read operations ---

func (s *playlists) GetAll(ctx context.Context, options ...model.QueryOptions) (model.Playlists, error) {
	return s.ds.Playlist().GetAll(ctx, options...)
}

func (s *playlists) Get(ctx context.Context, id string) (*model.Playlist, error) {
	return s.ds.Playlist().Get(ctx, id)
}

func (s *playlists) GetWithTracks(ctx context.Context, id string) (*model.Playlist, error) {
	return s.ds.Playlist().GetWithTracks(ctx, id, true, false)
}

func (s *playlists) GetPlaylists(ctx context.Context, mediaFileId string) (model.Playlists, error) {
	return s.ds.Playlist().GetPlaylists(ctx, mediaFileId)
}

// Tracks scopes a repository to one playlist's tracks, for callers that page or stream them rather
// than loading every one like GetWithTracks. Gets first because PlaylistRepository.Tracks discards
// its error behind a nil (and warns), and this is probed with ids that are usually not playlists.
func (s *playlists) Tracks(ctx context.Context, id string) (model.PlaylistTrackRepository, error) {
	repo := s.ds.Playlist()
	if _, err := repo.Get(ctx, id); err != nil {
		return nil, err
	}
	tracks := repo.Tracks(ctx, id, true)
	if tracks == nil {
		return nil, model.ErrNotFound
	}
	return tracks, nil
}

// --- Mutation operations ---

// Create creates a new playlist (when name is provided) or replaces tracks on an existing
// playlist (when playlistId is provided). This matches the Subsonic createPlaylist semantics.
func (s *playlists) Create(ctx context.Context, playlistId string, name string, ids []string) (string, error) {
	usr, _ := request.UserFrom(ctx)
	refs := s.classifyTrackRefs(ctx, ids)
	err := s.ds.WithTxImmediate(func(tx model.DataStore) error {
		var pls *model.Playlist
		var err error

		if playlistId != "" {
			pls, err = tx.Playlist().Get(ctx, playlistId)
			if err != nil {
				return err
			}
			// Ownership first: a non-owner must get ErrNotAuthorized, not a read-only conflict.
			if !usr.IsAdmin && pls.OwnerID != usr.ID {
				return model.ErrNotAuthorized
			}
			if !pls.TracksEditable() {
				return model.ErrPlaylistNotEditable
			}
		} else {
			pls = &model.Playlist{Name: name}
			pls.OwnerID = usr.ID
		}
		pls.Tracks = nil
		pls.AddTrackRefs(refs)

		err = tx.Playlist().Put(ctx, pls)
		playlistId = pls.ID
		return err
	})
	return playlistId, err
}

// classifyTrackRefs splits a raw list of IDs (as sent by a Subsonic or
// native REST client) into song vs. podcast episode references. An ID that
// matches a podcast episode which isn't downloaded yet is dropped rather
// than added as a broken reference - only downloaded episodes may belong
// to a playlist, since a playlist entry has no way to represent "stream
// this from the source URL" the way stream.view does.
func (s *playlists) classifyTrackRefs(ctx context.Context, ids []string) []model.PlaylistTrackRef {
	if len(ids) == 0 {
		return nil
	}
	episodesByID := map[string]model.PodcastEpisode{}
	episodes, err := s.ds.PodcastEpisode().GetAll(ctx, model.QueryOptions{Filters: squirrel.Eq{"podcast_episode.id": ids}})
	if err != nil {
		log.Warn(ctx, "Error checking for podcast episodes among playlist track ids", err)
	} else {
		for _, ep := range episodes {
			episodesByID[ep.ID] = ep
		}
	}

	refs := make([]model.PlaylistTrackRef, 0, len(ids))
	for _, id := range ids {
		if ep, ok := episodesByID[id]; ok {
			if !ep.IsDownloaded() {
				log.Warn(ctx, "Skipping podcast episode not downloaded, can't be added to a playlist", "id", id)
				continue
			}
			refs = append(refs, model.PlaylistTrackRef{ID: id, ItemType: model.PlaylistTrackPodcastEpisode})
			continue
		}
		refs = append(refs, model.PlaylistTrackRef{ID: id, ItemType: model.PlaylistTrackSong})
	}
	return refs
}

func (s *playlists) Delete(ctx context.Context, id string) error {
	pls, err := s.checkWritable(ctx, id)
	if err != nil {
		return err
	}

	// Clean up custom cover image file if one exists
	if path := pls.UploadedImagePath(); path != "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			log.Warn(ctx, "Failed to remove playlist image on delete", "path", path, err)
		}
	}

	return s.ds.Playlist().Delete(ctx, id)
}

func (s *playlists) Update(ctx context.Context, playlistID string,
	name *string, comment *string, public *bool,
	idsToAdd []string, idxToRemove []int) error {
	var pls *model.Playlist
	var err error
	hasTrackChanges := len(idsToAdd) > 0 || len(idxToRemove) > 0
	if hasTrackChanges {
		pls, err = s.checkTracksEditable(ctx, playlistID)
	} else {
		pls, err = s.checkWritable(ctx, playlistID)
	}
	if err != nil {
		return err
	}
	refs := s.classifyTrackRefs(ctx, idsToAdd)
	return s.ds.WithTxImmediate(func(tx model.DataStore) error {
		repo := tx.Playlist()

		if len(idxToRemove) > 0 {
			tracksRepo := repo.Tracks(ctx, playlistID, false)
			// Indexes refer to GetWithTracks' list, which hides missing and inaccessible-library tracks.
			visible, err := tracksRepo.GetPositionIDs(ctx, model.QueryOptions{Sort: "id", Filters: squirrel.Eq{"missing": false}})
			if err != nil {
				return err
			}
			positions := make([]string, 0, len(idxToRemove))
			for _, idx := range idxToRemove {
				if idx >= 0 && idx < len(visible) {
					positions = append(positions, visible[idx])
				}
			}
			if len(positions) > 0 {
				if err := tracksRepo.Delete(ctx, positions...); err != nil {
					return err
				}
			}
			if len(refs) > 0 {
				if _, err := tracksRepo.AddItems(ctx, refs); err != nil {
					return err
				}
			}
			return s.updateMetadata(ctx, tx, pls, name, comment, public)
		}

		if len(refs) > 0 {
			if _, err := repo.Tracks(ctx, playlistID, false).AddItems(ctx, refs); err != nil {
				return err
			}
		}
		if name == nil && comment == nil && public == nil {
			return nil
		}
		// Reuse the playlist from checkWritable (no tracks loaded, so Put only refreshes counters)
		return s.updateMetadata(ctx, tx, pls, name, comment, public)
	})
}

// SetGroup moves a playlist into the named group, or out of any group when the name is empty. It does
// not touch updatedAt, so cover-art URLs stay stable.
func (s *playlists) SetGroup(ctx context.Context, playlistID string, group string) error {
	pls, err := s.checkWritable(ctx, playlistID)
	if err != nil {
		return err
	}
	name, err := s.canonicalGroup(ctx, s.ds, pls.OwnerID, group)
	if err != nil {
		return err
	}
	if name == pls.GroupName {
		return nil
	}
	pls.GroupName = name
	return s.ds.Playlist().Put(ctx, pls, "group_name")
}

// canonicalGroup normalizes a group name and, when the owner already has a group with the same name
// ignoring case, returns that group's spelling, so "ai moods" and "AI Moods" never become two groups.
func (s *playlists) canonicalGroup(ctx context.Context, ds model.DataStore, ownerID, name string) (string, error) {
	group, err := model.NormalizePlaylistGroup(name)
	if err != nil || group == "" {
		return group, err
	}
	existing, err := ds.Playlist().GetAll(ctx, model.QueryOptions{
		Max: 1,
		Filters: squirrel.And{
			squirrel.Eq{"playlist.owner_id": ownerID},
			squirrel.Expr("playlist.group_name = ? COLLATE NOCASE", group),
		},
	})
	if err != nil {
		return "", err
	}
	if len(existing) > 0 {
		return existing[0].GroupName, nil
	}
	return group, nil
}

// --- Permission helpers ---

// checkWritable fetches the playlist and verifies the current user can modify it.
func (s *playlists) checkWritable(ctx context.Context, id string) (*model.Playlist, error) {
	pls, err := s.ds.Playlist().Get(ctx, id)
	if err != nil {
		return nil, err
	}
	usr, _ := request.UserFrom(ctx)
	if !usr.IsAdmin && pls.OwnerID != usr.ID {
		return nil, model.ErrNotAuthorized
	}
	return pls, nil
}

// checkTracksEditable verifies the user owns the playlist and its tracks are editable.
func (s *playlists) checkTracksEditable(ctx context.Context, playlistID string) (*model.Playlist, error) {
	pls, err := s.checkWritable(ctx, playlistID)
	if err != nil {
		return nil, err
	}
	if !pls.TracksEditable() {
		return nil, model.ErrPlaylistNotEditable
	}
	return pls, nil
}

// updateMetadata applies optional metadata changes to a playlist and persists it.
// Accepts a DataStore parameter so it can be used inside transactions.
// The caller is responsible for permission checks.
func (s *playlists) updateMetadata(ctx context.Context, ds model.DataStore, pls *model.Playlist, name *string, comment *string, public *bool) error {
	if name != nil {
		pls.Name = *name
	}
	if comment != nil {
		pls.Comment = *comment
	}
	if public != nil {
		pls.Public = *public
	}
	return ds.Playlist().Put(ctx, pls)
}

// --- Track management operations ---

func (s *playlists) AddTracks(ctx context.Context, playlistID string, ids []string) (int, error) {
	if _, err := s.checkTracksEditable(ctx, playlistID); err != nil {
		return 0, err
	}
	refs := s.classifyTrackRefs(ctx, ids)
	return s.ds.Playlist().Tracks(ctx, playlistID, false).AddItems(ctx, refs)
}

// InsertTracks adds tracks before the 1-based position pos; a position past the end appends.
func (s *playlists) InsertTracks(ctx context.Context, playlistID string, ids []string, pos int) (int, error) {
	if _, err := s.checkTracksEditable(ctx, playlistID); err != nil {
		return 0, err
	}
	var count int
	// Immediate: a deferred tx that reads before shifting fails at once with SQLITE_BUSY under
	// concurrent writers instead of waiting for the lock.
	err := s.ds.WithTxImmediate(func(tx model.DataStore) error {
		var err error
		count, err = tx.Playlist().Tracks(ctx, playlistID, false).Insert(ctx, ids, pos)
		return err
	})
	return count, err
}

func (s *playlists) AddAlbums(ctx context.Context, playlistID string, albumIds []string) (int, error) {
	if _, err := s.checkTracksEditable(ctx, playlistID); err != nil {
		return 0, err
	}
	return s.ds.Playlist().Tracks(ctx, playlistID, false).AddAlbums(ctx, albumIds)
}

func (s *playlists) AddArtists(ctx context.Context, playlistID string, artistIds []string) (int, error) {
	if _, err := s.checkTracksEditable(ctx, playlistID); err != nil {
		return 0, err
	}
	return s.ds.Playlist().Tracks(ctx, playlistID, false).AddArtists(ctx, artistIds)
}

func (s *playlists) AddDiscs(ctx context.Context, playlistID string, discs []model.DiscID) (int, error) {
	if _, err := s.checkTracksEditable(ctx, playlistID); err != nil {
		return 0, err
	}
	return s.ds.Playlist().Tracks(ctx, playlistID, false).AddDiscs(ctx, discs)
}

func (s *playlists) RemoveTracks(ctx context.Context, playlistID string, trackIds []string) error {
	if _, err := s.checkTracksEditable(ctx, playlistID); err != nil {
		return err
	}
	return s.ds.WithTx(func(tx model.DataStore) error {
		return tx.Playlist().Tracks(ctx, playlistID, false).Delete(ctx, trackIds...)
	})
}

func (s *playlists) ReorderTrack(ctx context.Context, playlistID string, pos int, newPos int) error {
	if _, err := s.checkTracksEditable(ctx, playlistID); err != nil {
		return err
	}
	return s.ds.WithTxImmediate(func(tx model.DataStore) error {
		return tx.Playlist().Tracks(ctx, playlistID, false).Reorder(ctx, pos, newPos)
	})
}

// --- Cover art operations ---

func (s *playlists) SetImage(ctx context.Context, playlistID string, reader io.Reader, ext string) error {
	pls, err := s.checkWritable(ctx, playlistID)
	if err != nil {
		return err
	}

	oldPath := pls.UploadedImagePath()
	filename, err := s.imgUpload.SetImage(ctx, consts.EntityPlaylist, pls.ID, pls.Name, oldPath, reader, ext)
	if err != nil {
		return err
	}

	pls.UploadedImage = filename
	if err := s.ds.Playlist().Put(ctx, pls); err != nil {
		return err
	}
	s.imgUpload.EnqueueArtwork(ctx, consts.EntityPlaylist, pls.ID)
	return nil
}

func (s *playlists) RemoveImage(ctx context.Context, playlistID string) error {
	pls, err := s.checkWritable(ctx, playlistID)
	if err != nil {
		return err
	}

	if err := s.imgUpload.RemoveImage(ctx, pls.UploadedImagePath()); err != nil {
		return err
	}

	pls.UploadedImage = ""
	if err := s.ds.Playlist().Put(ctx, pls); err != nil {
		return err
	}
	s.imgUpload.EnqueueArtwork(ctx, consts.EntityPlaylist, pls.ID)
	return nil
}
