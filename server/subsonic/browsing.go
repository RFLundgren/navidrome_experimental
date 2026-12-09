package subsonic

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/consts"
	"github.com/navidrome/navidrome/core/publicurl"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/server/filter"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	"github.com/navidrome/navidrome/utils"
	"github.com/navidrome/navidrome/utils/req"
	"github.com/navidrome/navidrome/utils/slice"
)

func (api *Router) GetMusicFolders(r *http.Request) (*responses.Subsonic, error) {
	libraries := getUserAccessibleLibraries(r.Context())

	folders := make([]responses.MusicFolder, len(libraries))
	for i, f := range libraries {
		folders[i].Id = int32(f.ID)
		folders[i].Name = f.Name
	}
	response := newResponse()
	response.MusicFolders = &responses.MusicFolders{Folders: folders}
	return response, nil
}

func (api *Router) getArtist(r *http.Request, libIds []int, ifModifiedSince time.Time) (model.ArtistIndexes, int64, error) {
	ctx := r.Context()

	lastScanStr, err := api.ds.Property().DefaultGet(ctx, consts.LastScanStartTimeKey, "")
	if err != nil {
		log.Error(ctx, "Error retrieving last scan start time", err)
		return nil, 0, err
	}
	lastScan := time.Now()
	if lastScanStr != "" {
		lastScan, err = time.Parse(time.RFC3339, lastScanStr)
	}

	var indexes model.ArtistIndexes
	if lastScan.After(ifModifiedSince) {
		indexes, err = api.ds.Artist().GetIndex(ctx, false, libIds, model.RoleAlbumArtist)
		if err != nil {
			log.Error(ctx, "Error retrieving Indexes", err)
			return nil, 0, err
		}
		if len(indexes) == 0 {
			log.Debug(ctx, "No artists found in library", "libId", libIds)
			return nil, 0, newError(responses.ErrorDataNotFound, "Library not found or empty")
		}
	}

	return indexes, lastScan.UnixMilli(), err
}

func (api *Router) getArtistIndex(r *http.Request, libIds []int, ifModifiedSince time.Time) (*responses.Indexes, error) {
	indexes, modified, err := api.getArtist(r, libIds, ifModifiedSince)
	if err != nil {
		return nil, err
	}

	res := &responses.Indexes{
		IgnoredArticles: conf.Server().IgnoredArticles,
		LastModified:    modified,
	}

	res.Index = make([]responses.Index, len(indexes))
	for i, idx := range indexes {
		res.Index[i].Name = idx.ID
		res.Index[i].Artists = slice.MapWithArg(idx.Artists, r, toArtist)
	}
	return res, nil
}

func (api *Router) getArtistIndexID3(r *http.Request, libIds []int, ifModifiedSince time.Time) (*responses.Artists, error) {
	indexes, modified, err := api.getArtist(r, libIds, ifModifiedSince)
	if err != nil {
		return nil, err
	}

	res := &responses.Artists{
		IgnoredArticles: conf.Server().IgnoredArticles,
		LastModified:    modified,
	}

	res.Index = make([]responses.IndexID3, len(indexes))
	for i, idx := range indexes {
		res.Index[i].Name = idx.ID
		res.Index[i].Artists = slice.MapWithArg(idx.Artists, r, toArtistID3)
	}
	return res, nil
}

func folderIndexKey(name string) string {
	indexGroups := utils.ParseIndexGroups(conf.Server().IndexGroups)
	name = strings.ToLower(strings.TrimSpace(name))
	for prefix, group := range indexGroups {
		if strings.HasPrefix(name, strings.ToLower(prefix)) {
			return group
		}
	}
	return "#"
}

func folderAsIndexArtist(f model.Folder) responses.Artist {
	return responses.Artist{
		Id:       f.ID,
		Name:     f.Name,
		CoverArt: f.CoverArtID().String(),
	}
}

func userCanBrowsePhysicalFolders(ctx context.Context) bool {
	user := getUser(ctx)
	if user.IsAdmin {
		return true
	}
	enabled, configured := user.FeaturePermissions[model.FeatureFolders]
	return !configured || enabled
}

func (api *Router) getFolderIndex(r *http.Request, libIds []int, ifModifiedSince time.Time) (*responses.Indexes, error) {
	ctx := r.Context()

	lastScanStr, err := api.ds.Property().DefaultGet(ctx, consts.LastScanStartTimeKey, "")
	if err != nil {
		log.Error(ctx, "Error retrieving last scan start time", err)
		return nil, err
	}
	lastScan := time.Now()
	if lastScanStr != "" {
		lastScan, err = time.Parse(time.RFC3339, lastScanStr)
		if err != nil {
			return nil, err
		}
	}

	res := &responses.Indexes{
		IgnoredArticles: conf.Server().IgnoredArticles,
		LastModified:    lastScan.UnixMilli(),
	}
	if !lastScan.After(ifModifiedSince) {
		return res, nil
	}

	var folders model.Folders
	for _, lib := range getUserAccessibleLibraries(ctx) {
		if !slices.Contains(libIds, lib.ID) {
			continue
		}

		rootID := model.FolderID(lib, ".")
		topLevel, err := api.ds.Folder().GetAll(ctx, filter.ByParentID(rootID))
		if err != nil {
			return nil, err
		}
		// Keep the explicit checks even though the SQL repository already applies
		// ByParentID. Besides making the library boundary obvious, this also keeps
		// alternate/mock repositories from leaking unrelated folders into the index.
		for _, f := range topLevel {
			if f.LibraryID == lib.ID && f.ParentID == rootID && !f.Missing {
				folders = append(folders, f)
			}
		}
	}

	slices.SortFunc(folders, func(a, b model.Folder) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	grouped := make(map[string][]responses.Artist)
	for _, folder := range folders {
		key := folderIndexKey(folder.Name)
		entry := folderAsIndexArtist(folder)
		if artistID, resolveErr := api.artistIDForPhysicalFolder(ctx, folder); resolveErr == nil && artistID != "" {
			if artist, artistErr := api.ds.Artist().Get(ctx, artistID); artistErr == nil {
				entry.CoverArt = artist.CoverArtID().String()
				entry.ArtistImageUrl = publicurl.ImageURL(ctx, artist.CoverArtID(), 600)
			}
		}
		grouped[key] = append(grouped[key], entry)
	}

	keys := make([]string, 0, len(grouped))
	for key := range grouped {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	res.Index = make([]responses.Index, 0, len(keys))
	for _, key := range keys {
		res.Index = append(res.Index, responses.Index{Name: key, Artists: grouped[key]})
	}
	return res, nil
}

func (api *Router) GetIndexes(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	musicFolderIds, err := selectedMusicFolderIds(r, false)
	if err != nil {
		return nil, err
	}
	ifModifiedSince := p.TimeOr("ifModifiedSince", time.Time{})

	var res *responses.Indexes
	if conf.Server().Subsonic.FolderBrowsing && userCanBrowsePhysicalFolders(r.Context()) {
		res, err = api.getFolderIndex(r, musicFolderIds, ifModifiedSince)
	} else {
		res, err = api.getArtistIndex(r, musicFolderIds, ifModifiedSince)
	}
	if err != nil {
		return nil, err
	}

	response := newResponse()
	response.Indexes = res
	return response, nil
}

func (api *Router) GetArtists(r *http.Request) (*responses.Subsonic, error) {
	musicFolderIds, _ := selectedMusicFolderIds(r, false)

	res, err := api.getArtistIndexID3(r, musicFolderIds, time.Time{})
	if err != nil {
		return nil, err
	}

	response := newResponse()
	response.Artist = res
	return response, nil
}

func (api *Router) GetMusicDirectory(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	id, _ := p.String("id")
	ctx := r.Context()

	// 1. Try if it's a Library ID (numeric)
	if libID, err := strconv.Atoi(id); err == nil {
		lib, err := api.ds.Library().Get(ctx, libID)
		if err == nil {
			// Check access
			accessibleLibraryIds := slice.Map(getUserAccessibleLibraries(ctx), func(lib model.Library) int { return lib.ID })
			if slices.Contains(accessibleLibraryIds, libID) {
				dir, err := api.buildLibraryDirectory(ctx, lib)
				if err != nil {
					return nil, err
				}
				response := newResponse()
				response.Directory = dir
				return response, nil
			}
		}
	}

	// 2. Existing logic with Folder support added to GetEntityByID
	entity, err := model.GetEntityByID(ctx, api.ds, id)
	if errors.Is(err, model.ErrNotFound) {
		log.Error(r, "Requested ID not found ", "id", id)
		return nil, newError(responses.ErrorDataNotFound, "Directory not found")
	}
	if err != nil {
		log.Error(err)
		return nil, err
	}

	var dir *responses.Directory

	switch v := entity.(type) {
	case *model.Artist:
		dir, err = api.buildArtistDirectory(ctx, v)
	case *model.Album:
		dir, err = api.buildAlbumDirectory(ctx, v)
	case *model.Folder:
		dir, err = api.buildFolderDirectory(ctx, v)
	default:
		log.Error(r, "Requested ID of invalid type", "id", id, "entity", v)
		return nil, newError(responses.ErrorDataNotFound, "Directory not found")
	}

	if err != nil {
		log.Error(err)
		return nil, err
	}

	response := newResponse()
	response.Directory = dir
	return response, nil
}

func (api *Router) buildFolderDirectory(ctx context.Context, f *model.Folder) (*responses.Directory, error) {
	dir := &responses.Directory{}
	dir.Id = f.ID
	dir.Name = f.Name
	dir.Parent = f.ParentID
	if dir.Parent == "" {
		dir.Parent = strconv.Itoa(f.LibraryID)
	}

	subfolders, err := api.ds.Folder().GetAll(ctx, filter.ByParentID(f.ID))
	if err != nil {
		return nil, err
	}

	mfs, err := api.ds.MediaFile().GetAll(ctx, filter.SongsByFolder(f.ID))
	if err != nil {
		return nil, err
	}

	dir.Child = make([]responses.Child, 0, len(subfolders)+len(mfs))
	for _, subfolder := range subfolders {
		child := childFromFolder(ctx, subfolder)
		api.applyPhysicalArtistMetadata(ctx, subfolder, &child)
		dir.Child = append(dir.Child, child)
	}
	dir.Child = append(dir.Child, slice.MapWithArg(mfs, ctx, childFromMediaFile)...)
	api.applyPhysicalArtistDirectoryMetadata(ctx, *f, dir)

	return dir, nil
}

func (api *Router) buildLibraryDirectory(ctx context.Context, lib *model.Library) (*responses.Directory, error) {
	rootFolder, err := api.ds.Folder().GetByPath(ctx, *lib, ".")
	if err != nil {
		return nil, err
	}
	dir, err := api.buildFolderDirectory(ctx, rootFolder)
	if err != nil {
		return nil, err
	}
	dir.Id = strconv.Itoa(lib.ID)
	dir.Name = lib.Name
	dir.Parent = "" // Libraries are root
	return dir, nil
}

func (api *Router) GetArtist(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	id, _ := p.String("id")
	ctx := r.Context()

	artist, err := api.ds.Artist().Get(ctx, id)
	if errors.Is(err, model.ErrNotFound) {
		log.Error(ctx, "Requested ArtistID not found ", "id", id)
		return nil, newError(responses.ErrorDataNotFound, "Artist not found")
	}
	if err != nil {
		log.Error(ctx, "Error retrieving artist", "id", id, err)
		return nil, err
	}

	response := newResponse()
	response.ArtistWithAlbumsID3, err = api.buildArtist(r, artist)
	if err != nil {
		log.Error(ctx, "Error retrieving albums by artist", "id", artist.ID, "name", artist.Name, err)
	}
	return response, err
}

func (api *Router) GetAlbum(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	id, _ := p.String("id")

	ctx := r.Context()

	album, err := api.ds.Album().Get(ctx, id)
	if errors.Is(err, model.ErrNotFound) {
		log.Error(ctx, "Requested AlbumID not found ", "id", id)
		return nil, newError(responses.ErrorDataNotFound, "Album not found")
	}
	if err != nil {
		log.Error(ctx, "Error retrieving album", "id", id, err)
		return nil, err
	}

	mfs, err := api.ds.MediaFile().GetAll(ctx, filter.SongsByAlbum(id))
	if err != nil {
		log.Error(ctx, "Error retrieving tracks from album", "id", id, "name", album.Name, err)
		return nil, err
	}

	response := newResponse()
	response.AlbumWithSongsID3 = api.buildAlbum(ctx, album, mfs)
	return response, nil
}

func (api *Router) GetAlbumInfo(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	id, err := p.String("id")
	ctx := r.Context()

	if err != nil {
		return nil, err
	}

	album, err := api.provider.UpdateAlbumInfo(ctx, id)

	if err != nil {
		return nil, err
	}

	response := newResponse()
	response.AlbumInfo = &responses.AlbumInfo{}
	response.AlbumInfo.Notes = album.Description
	if !album.ImageAbsent {
		response.AlbumInfo.SmallImageUrl = publicurl.ImageURL(r.Context(), album.CoverArtID(), 300)
		response.AlbumInfo.MediumImageUrl = publicurl.ImageURL(r.Context(), album.CoverArtID(), 600)
		response.AlbumInfo.LargeImageUrl = publicurl.ImageURL(r.Context(), album.CoverArtID(), 1200)
	}

	response.AlbumInfo.LastFmUrl = album.ExternalUrl
	response.AlbumInfo.MusicBrainzID = album.MbzAlbumID

	return response, nil
}

func (api *Router) GetSong(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	id, _ := p.String("id")
	ctx := r.Context()

	mf, err := api.ds.MediaFile().Get(ctx, id)
	if errors.Is(err, model.ErrNotFound) {
		log.Error(r, "Requested MediaFileID not found ", "id", id)
		return nil, newError(responses.ErrorDataNotFound, "Song not found")
	}
	if err != nil {
		log.Error(r, "Error retrieving MediaFile", "id", id, err)
		return nil, err
	}

	response := newResponse()
	response.Song = new(childFromMediaFile(ctx, *mf))
	return response, nil
}

func (api *Router) GetGenres(r *http.Request) (*responses.Subsonic, error) {
	ctx := r.Context()
	genres, err := api.ds.Genre().GetAll(ctx, model.QueryOptions{Sort: "song_count, album_count, name desc", Order: "desc"})
	if err != nil {
		log.Error(r, err)
		return nil, err
	}
	for i, g := range genres {
		if g.Name == "" {
			genres[i].Name = "<Empty>"
		}
	}

	response := newResponse()
	response.Genres = toGenres(genres)
	return response, nil
}

// artistIDForPhysicalFolder returns the ID of a real artist when a physical
// folder looks like an artist folder. The match is deliberately conservative:
// the folder name must match exactly (case-insensitively) and that artist must
// actually have at least one track somewhere in the folder subtree. Ambiguous
// matches are ignored.
func (api *Router) artistIDForPhysicalFolder(ctx context.Context, folder model.Folder) (string, error) {
	folderName := strings.TrimSpace(folder.Name)
	if folderName == "" || folderName == "." {
		return "", nil
	}

	// QueryOptions filters are raw SQL predicates at repository level, so use
	// fully-qualified columns here. artistRepository joins library_artist when
	// selecting artists, making an unqualified library_id ambiguous.
	artists, err := api.ds.Artist().GetAll(ctx, model.QueryOptions{
		Max: 25,
		Filters: squirrel.And{
			squirrel.Expr("artist.name = ? COLLATE NOCASE", folderName),
			squirrel.Eq{"library_artist.library_id": folder.LibraryID},
			squirrel.Eq{"artist.missing": false},
		},
	})
	if err != nil {
		return "", err
	}

	var matchedID string
	for _, artist := range artists {
		if !strings.EqualFold(strings.TrimSpace(artist.Name), folderName) {
			continue
		}

		// media_file_artists is the authoritative relation between tracks and
		// artists. Use it instead of parsing the participants JSON here. The
		// recursive CTE follows parent_id, so this also works for artist folders
		// whose tracks live only in album subdirectories.
		count, err := api.ds.MediaFile().CountAll(ctx, model.QueryOptions{
			Filters: squirrel.And{
				squirrel.Expr(`media_file.folder_id IN (
					WITH RECURSIVE folder_tree(id) AS (
						SELECT id FROM folder WHERE id = ? AND library_id = ? AND missing = 0
						UNION ALL
						SELECT f.id FROM folder f
						JOIN folder_tree ft ON f.parent_id = ft.id
						WHERE f.library_id = ? AND f.missing = 0
					)
					SELECT id FROM folder_tree
				)`, folder.ID, folder.LibraryID, folder.LibraryID),
				squirrel.Expr(`EXISTS (
					SELECT 1 FROM media_file_artists mfa
					WHERE mfa.media_file_id = media_file.id
					  AND mfa.artist_id = ?
					  AND mfa.role IN ('artist', 'albumartist')
				)`, artist.ID),
				squirrel.Eq{"media_file.library_id": folder.LibraryID},
				squirrel.Eq{"media_file.missing": false},
			},
		})
		if err != nil {
			return "", err
		}
		if count == 0 {
			continue
		}

		if matchedID != "" && matchedID != artist.ID {
			return "", nil
		}
		matchedID = artist.ID
	}

	return matchedID, nil
}

// applyPhysicalArtistMetadata enriches a physical folder with normal artist
// metadata when the folder maps unambiguously to a real Navidrome artist. The
// folder ID itself is deliberately left untouched so folder navigation keeps
// using getMusicDirectory, while ArtistId points clients at the real artist for
// biographies and other metadata.
func (api *Router) applyPhysicalArtistMetadata(ctx context.Context, folder model.Folder, child *responses.Child) {
	artistID, err := api.artistIDForPhysicalFolder(ctx, folder)
	if err != nil || artistID == "" {
		return
	}
	artist, err := api.ds.Artist().Get(ctx, artistID)
	if err != nil {
		return
	}

	child.ArtistId = artist.ID
	child.CoverArt = artist.CoverArtID().String()
	child.SongCount = int32(artist.SongCount)

	// DSub decides whether a directory entry is an album with the heuristic
	//     parent != null || artist != null
	// and only requests getArtistInfo for directory entries that are *not*
	// considered albums. Physical folders normally carry Parent, so an artist
	// folder nested below a category (e.g. Rock/a-ha) is otherwise treated as
	// an album and DSub never asks for its biography. For an unambiguously
	// resolved artist folder, omit those two album signals for DSub only. The
	// getMusicDirectory response for the folder still contains its real Parent,
	// so navigation/backtracking remains intact.
	if player, ok := request.PlayerFrom(ctx); ok && strings.Contains(strings.ToLower(player.Client), "dsub") {
		child.Parent = ""
		child.Artist = ""
	} else {
		child.Artist = artist.Name
	}
}

func (api *Router) applyPhysicalArtistDirectoryMetadata(ctx context.Context, folder model.Folder, dir *responses.Directory) {
	artistID, err := api.artistIDForPhysicalFolder(ctx, folder)
	if err != nil || artistID == "" {
		return
	}
	artist, err := api.ds.Artist().Get(ctx, artistID)
	if err != nil {
		return
	}

	dir.Artist = artist.Name
	dir.ArtistId = artist.ID
	dir.CoverArt = artist.CoverArtID().String()
	dir.SongCount = int32(artist.SongCount)
	dir.AlbumCount = int32(artist.AlbumCount)
}

func (api *Router) getArtistInfo(r *http.Request) (*responses.ArtistInfoBase, *model.Artists, error) {
	ctx := r.Context()
	p := req.Params(r)
	id, err := p.String("id")
	if err != nil {
		return nil, nil, err
	}
	count := p.IntOr("count", 20)
	includeNotPresent := p.BoolOr("includeNotPresent", false)

	// Folder-based Subsonic clients can treat entries returned by getIndexes
	// as artists and query getArtistInfo using the same folder ID. If the physical
	// folder can be mapped unambiguously to a real artist in the same library,
	// use that artist so clients supporting these metadata can show biographies,
	// artist images, and related information. Otherwise return an empty successful
	// response instead of a misleading data-not-found error.
	if folder, folderErr := api.ds.Folder().Get(ctx, id); folderErr == nil {
		artistID, resolveErr := api.artistIDForPhysicalFolder(ctx, *folder)
		if resolveErr != nil {
			return nil, nil, resolveErr
		}
		if artistID == "" {
			emptySimilar := model.Artists{}
			return &responses.ArtistInfoBase{}, &emptySimilar, nil
		}
		id = artistID
	} else if !errors.Is(folderErr, model.ErrNotFound) {
		return nil, nil, folderErr
	}

	artist, err := api.provider.UpdateArtistInfo(ctx, id, count, includeNotPresent)
	if err != nil {
		return nil, nil, err
	}

	base := responses.ArtistInfoBase{}
	base.Biography = artist.Biography
	if !artist.ImageAbsent {
		base.SmallImageUrl = publicurl.ImageURL(r.Context(), artist.CoverArtID(), 300)
		base.MediumImageUrl = publicurl.ImageURL(r.Context(), artist.CoverArtID(), 600)
		base.LargeImageUrl = publicurl.ImageURL(r.Context(), artist.CoverArtID(), 1200)
	}
	base.LastFmUrl = artist.ExternalUrl
	base.MusicBrainzID = artist.MbzArtistID

	return &base, &artist.SimilarArtists, nil
}

func (api *Router) GetArtistInfo(r *http.Request) (*responses.Subsonic, error) {
	base, similarArtists, err := api.getArtistInfo(r)
	if err != nil {
		return nil, err
	}

	response := newResponse()
	response.ArtistInfo = &responses.ArtistInfo{}
	response.ArtistInfo.ArtistInfoBase = *base

	for _, s := range *similarArtists {
		similar := toArtist(r, s)
		if s.ID == "" {
			similar.Id = "-1"
		}
		response.ArtistInfo.SimilarArtist = append(response.ArtistInfo.SimilarArtist, similar)
	}
	return response, nil
}

func (api *Router) GetArtistInfo2(r *http.Request) (*responses.Subsonic, error) {
	base, similarArtists, err := api.getArtistInfo(r)
	if err != nil {
		return nil, err
	}

	response := newResponse()
	response.ArtistInfo2 = &responses.ArtistInfo2{}
	response.ArtistInfo2.ArtistInfoBase = *base

	for _, s := range *similarArtists {
		similar := toArtistID3(r, s)
		if s.ID == "" {
			similar.Id = "-1"
		}
		response.ArtistInfo2.SimilarArtist = append(response.ArtistInfo2.SimilarArtist, similar)
	}
	return response, nil
}

func (api *Router) GetSimilarSongs(r *http.Request) (*responses.Subsonic, error) {
	ctx := r.Context()
	p := req.Params(r)
	id, err := p.String("id")
	if err != nil {
		return nil, err
	}
	count := p.IntOr("count", 50)

	songs, err := api.provider.SimilarSongs(ctx, id, count)
	if err != nil {
		return nil, err
	}

	response := newResponse()
	response.SimilarSongs = &responses.SimilarSongs{
		Song: slice.MapWithArg(songs, ctx, childFromMediaFile),
	}
	return response, nil
}

func (api *Router) GetSimilarSongs2(r *http.Request) (*responses.Subsonic, error) {
	res, err := api.GetSimilarSongs(r)
	if err != nil {
		return nil, err
	}

	response := newResponse()
	response.SimilarSongs2 = &responses.SimilarSongs2{
		Song: res.SimilarSongs.Song,
	}
	return response, nil
}

func (api *Router) GetTopSongs(r *http.Request) (*responses.Subsonic, error) {
	ctx := r.Context()
	p := req.Params(r)
	id, idErr := p.String("id")
	artist, err := p.String("artist")
	if err != nil && idErr != nil {
		return nil, err
	}
	count := p.IntOr("count", 50)

	songs, err := api.provider.TopSongs(ctx, artist, id, count)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return nil, err
	}

	response := newResponse()
	response.TopSongs = &responses.TopSongs{
		Song: slice.MapWithArg(songs, ctx, childFromMediaFile),
	}
	return response, nil
}

func (api *Router) buildArtistDirectory(ctx context.Context, artist *model.Artist) (*responses.Directory, error) {
	dir := &responses.Directory{}
	dir.Id = artist.ID
	dir.Name = artist.Name
	dir.PlayCount = artist.PlayCount
	if artist.PlayCount > 0 {
		dir.Played = artist.PlayDate
	}
	dir.AlbumCount = getArtistAlbumCount(artist)
	dir.UserRating = int32(artist.Rating)
	if conf.Server().Subsonic.EnableAverageRating {
		dir.AverageRating = artist.AverageRating
	}
	if artist.Starred {
		dir.Starred = artist.StarredAt
	}

	albums, err := api.ds.Album().GetAll(ctx, filter.AlbumsByArtistID(artist.ID))
	if err != nil {
		return nil, err
	}

	dir.Child = slice.MapWithArg(albums, ctx, childFromAlbum)
	return dir, nil
}

func (api *Router) buildArtist(r *http.Request, artist *model.Artist) (*responses.ArtistWithAlbumsID3, error) {
	ctx := r.Context()
	a := &responses.ArtistWithAlbumsID3{}
	a.ArtistID3 = toArtistID3(r, *artist)

	albums, err := api.ds.Album().GetAll(ctx, filter.AlbumsByArtistID(artist.ID))
	if err != nil {
		return nil, err
	}

	a.Album = slice.MapWithArg(albums, ctx, buildAlbumID3)
	return a, nil
}

func (api *Router) buildAlbumDirectory(ctx context.Context, album *model.Album) (*responses.Directory, error) {
	dir := &responses.Directory{}
	dir.Id = album.ID
	dir.Name = album.FullName()
	dir.Parent = album.AlbumArtistID
	dir.PlayCount = album.PlayCount
	if album.PlayCount > 0 {
		dir.Played = album.PlayDate
	}
	dir.UserRating = int32(album.Rating)
	if conf.Server().Subsonic.EnableAverageRating {
		dir.AverageRating = album.AverageRating
	}
	dir.SongCount = int32(album.SongCount)
	dir.CoverArt = coverArtOrEmpty(album.CoverArtID(), album.ImageAbsent)
	if album.Starred {
		dir.Starred = album.StarredAt
	}

	mfs, err := api.ds.MediaFile().GetAll(ctx, filter.SongsByAlbum(album.ID))
	if err != nil {
		return nil, err
	}

	dir.Child = slice.MapWithArg(mfs, ctx, childFromMediaFile)
	return dir, nil
}

func (api *Router) buildAlbum(ctx context.Context, album *model.Album, mfs model.MediaFiles) *responses.AlbumWithSongsID3 {
	dir := &responses.AlbumWithSongsID3{}
	dir.AlbumID3 = buildAlbumID3(ctx, *album)
	dir.Song = slice.MapWithArg(mfs, ctx, childFromMediaFile)
	return dir
}
