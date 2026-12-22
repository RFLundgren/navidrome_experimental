package subsonic

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/deluan/rest"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/criteria"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	"github.com/navidrome/navidrome/utils/req"
	"github.com/navidrome/navidrome/utils/slice"
)

// Fork extension "smartPlaylists": lets Subsonic clients read, preview and save the rules of smart playlists.
// The wire contract is in SMART_PLAYLISTS_CLIENT_INTEGRATION.md.

const (
	defaultSmartPreviewSongs = 50
	maxSmartPreviewSongs     = 500
)

// GetSmartPlaylist returns a smart playlist's details and rules. Only its owner or an admin can read them.
func (api *Router) GetSmartPlaylist(r *http.Request) (*responses.Subsonic, error) {
	id, err := req.Params(r).String("id")
	if err != nil {
		return nil, err
	}
	pls, err := api.editableSmartPlaylist(r.Context(), id)
	if err != nil {
		return nil, err
	}
	return smartPlaylistResponse(pls)
}

// PreviewSmartPlaylist lists the songs that match a set of rules, without saving anything.
func (api *Router) PreviewSmartPlaylist(r *http.Request) (*responses.Subsonic, error) {
	ctx := r.Context()
	p := req.Params(r)
	rules, err := requestedRules(p)
	if err != nil {
		return nil, err
	}
	if rules == nil {
		return nil, newError(responses.ErrorMissingParameter, "required parameter rules is missing")
	}
	maxSongs := min(max(p.IntOr("count", defaultSmartPreviewSongs), 0), maxSmartPreviewSongs)
	count, songs, err := api.ds.Playlist().PreviewSmartPlaylist(ctx, *rules, maxSongs)
	if err != nil {
		return nil, smartPlaylistError(ctx, "Error previewing smart playlist", err)
	}
	response := newResponse()
	response.SmartPlaylistPreview = &responses.SmartPlaylistPreview{
		SongCount: count,
		Song:      slice.MapWithArg(songs, ctx, childFromMediaFile),
	}
	return response, nil
}

// SaveSmartPlaylist creates a smart playlist, or changes one when playlistId is sent. When changing one, only
// the parameters that were sent are touched.
func (api *Router) SaveSmartPlaylist(r *http.Request) (*responses.Subsonic, error) {
	ctx := r.Context()
	p := req.Params(r)
	id, _ := p.String("playlistId")
	name := p.StringPtr("name")
	if name != nil && *name == "" {
		return nil, newError(responses.ErrorMissingParameter, "the playlist name cannot be empty")
	}
	rules, err := requestedRules(p)
	if err != nil {
		return nil, err
	}
	if id == "" && (name == nil || rules == nil) {
		return nil, newError(responses.ErrorMissingParameter, "name and rules are required for a new smart playlist")
	}
	group, err := requestedGroup(p)
	if err != nil {
		return nil, err
	}
	if rules != nil {
		// Rules can be well-formed and still name an unknown field. Refuse them here, so a playlist that can
		// never be filled is not saved.
		if _, _, err := api.ds.Playlist().PreviewSmartPlaylist(ctx, *rules, 0); err != nil {
			return nil, smartPlaylistError(ctx, "Error checking smart playlist rules", err)
		}
	}

	entity := model.Playlist{Rules: rules}
	var cols []string
	if name != nil {
		entity.Name = *name
		cols = append(cols, "name")
	}
	if comment := p.StringPtr("comment"); comment != nil {
		entity.Comment = *comment
		cols = append(cols, "comment")
	}
	if public := p.BoolPtr("public"); public != nil {
		entity.Public = *public
		cols = append(cols, "public")
	}
	if rules != nil {
		cols = append(cols, "rules")
	}

	repo, ok := api.playlists.Repository().(rest.Persistable[model.Playlist])
	if !ok {
		return nil, errors.New("playlists cannot be saved")
	}
	if id == "" {
		if group != nil {
			entity.GroupName = *group
		}
		if id, err = repo.Save(ctx, &entity); err != nil {
			return nil, smartPlaylistError(ctx, "Error creating smart playlist", err)
		}
	} else {
		if _, err := api.editableSmartPlaylist(ctx, id); err != nil {
			return nil, err
		}
		if len(cols) > 0 {
			if err := repo.Update(ctx, id, entity, cols...); err != nil {
				return nil, smartPlaylistError(ctx, "Error updating smart playlist", err)
			}
		}
		if group != nil {
			if err := api.playlists.SetGroup(ctx, id, *group); err != nil {
				return nil, smartPlaylistError(ctx, "Error setting playlist group", err)
			}
		}
	}

	// Reading the playlist with its songs fills it from the new rules, so its song count is right straight away.
	pls, err := api.playlists.GetWithTracks(ctx, id)
	if err != nil {
		return nil, smartPlaylistError(ctx, "Error reading smart playlist", err)
	}
	return smartPlaylistResponse(pls)
}

func (api *Router) editableSmartPlaylist(ctx context.Context, id string) (*model.Playlist, error) {
	pls, err := api.playlists.Get(ctx, id)
	if err != nil {
		return nil, smartPlaylistError(ctx, "Error reading smart playlist", err)
	}
	if !canEditPlaylist(ctx, *pls) {
		return nil, newError(responses.ErrorAuthorizationFail)
	}
	if !pls.IsSmartPlaylist() {
		return nil, newError(responses.ErrorGeneric, "this is not a smart playlist")
	}
	return pls, nil
}

func canEditPlaylist(ctx context.Context, pls model.Playlist) bool {
	user, ok := request.UserFrom(ctx)
	return ok && (user.IsAdmin || pls.OwnerID == user.ID)
}

// requestedRules reads the "rules" parameter: the same JSON as an .nsp file's rules. It returns nil when the
// parameter was not sent.
func requestedRules(p *req.Values) (*criteria.Criteria, error) {
	raw := p.StringPtr("rules")
	if raw == nil {
		return nil, nil
	}
	var rules criteria.Criteria
	if err := json.Unmarshal([]byte(*raw), &rules); err != nil {
		return nil, newError(responses.ErrorGeneric, "invalid rules: %s", err.Error())
	}
	return &rules, nil
}

func smartPlaylistError(ctx context.Context, msg string, err error) error {
	switch {
	case errors.Is(err, model.ErrNotFound):
		return newError(responses.ErrorDataNotFound, "playlist not found")
	case errors.Is(err, model.ErrNotAuthorized), errors.Is(err, rest.ErrPermissionDenied):
		return newError(responses.ErrorAuthorizationFail)
	case errors.Is(err, model.ErrValidation):
		return newError(responses.ErrorGeneric, "%s", err.Error())
	}
	log.Error(ctx, msg, err)
	return err
}

func smartPlaylistResponse(pls *model.Playlist) (*responses.Subsonic, error) {
	rules, err := json.Marshal(pls.Rules)
	if err != nil {
		return nil, err
	}
	response := newResponse()
	response.SmartPlaylist = &responses.SmartPlaylist{
		Id:        pls.ID,
		Name:      pls.Name,
		Comment:   pls.Comment,
		Public:    pls.Public,
		Group:     pls.GroupName,
		SongCount: int32(pls.SongCount),
		Synced:    pls.Path != "" && pls.Sync,
		Rules:     string(rules),
	}
	return response, nil
}
