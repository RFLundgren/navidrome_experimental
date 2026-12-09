package nativeapi

import (
	"encoding/json"
	"net/http"
	"net/url"

	. "github.com/Masterminds/squirrel"
	"github.com/deluan/rest"
	"github.com/go-chi/chi/v5"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/persistence"
)

func (api *Router) addMediaFileTagRoutes(r chi.Router) {
	r.Route("/mediaFileTag", func(r chi.Router) {
		r.Get("/", api.tagsForSong())
		r.Get("/names", api.allTagNames())
		r.Get("/counts", api.tagCounts())
		r.Get("/{tag}/randomSongs", api.tagRandomSongs())
		r.Post("/", api.tagSong())
		r.Delete("/", api.untagSong())
	})
}

type mediaFileTagPayload struct {
	MediaFileID string `json:"mediaFileId"`
	TagName     string `json:"tagName"`
}

// tagsForSong and allTagNames both accept an optional ?source=ai|user query
// param to narrow the result to one source; omitting it returns tags of any
// source, preserving this endpoint's original (pre-source) behavior.
func (api *Router) tagsForSong() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mediaFileID := r.URL.Query().Get("media_file_id")
		if mediaFileID == "" {
			http.Error(w, "media_file_id is required", http.StatusBadRequest)
			return
		}
		source := r.URL.Query().Get("source")
		tags, err := api.ds.MediaFileTag().TagsForSong(r.Context(), mediaFileID, source)
		if err != nil {
			_ = rest.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		_ = rest.RespondWithJSON(w, http.StatusOK, tags)
	}
}

func (api *Router) allTagNames() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		source := r.URL.Query().Get("source")
		tags, err := api.ds.MediaFileTag().AllTagNames(r.Context(), source)
		if err != nil {
			_ = rest.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		_ = rest.RespondWithJSON(w, http.StatusOK, tags)
	}
}

func (api *Router) tagSong() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p mediaFileTagPayload
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if p.MediaFileID == "" || p.TagName == "" {
			http.Error(w, "mediaFileId and tagName are required", http.StatusBadRequest)
			return
		}
		// This native REST API is the human-facing "My Tags" write path (as
		// opposed to Subsonic's setUserTag.view, which is AI Auto-Tagging's
		// own write path) - so every tag created here is source=user.
		if err := api.ds.MediaFileTag().TagSong(r.Context(), p.MediaFileID, p.TagName, model.MediaFileTagSourceUser); err != nil {
			_ = rest.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		_ = rest.RespondWithJSON(w, http.StatusOK, p)
	}
}

// tagCounts returns every distinct tag name (optionally scoped to a
// source=ai|user) paired with how many songs carry it - the chip-index data
// for the AI Tags / My Tags dashboards.
func (api *Router) tagCounts() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		source := r.URL.Query().Get("source")
		counts, err := api.ds.MediaFileTag().TagCounts(r.Context(), source)
		if err != nil {
			_ = rest.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		_ = rest.RespondWithJSON(w, http.StatusOK, counts)
	}
}

// tagFromPath reads the {tag} URL param. chi matches on the escaped path when the client escaped
// more than necessary, like the ":" in "mood:chill", and then hands the param over still escaped.
func tagFromPath(r *http.Request) string {
	tag := chi.URLParam(r, "tag")
	if r.URL.RawPath == "" {
		return tag
	}
	if decoded, err := url.PathUnescape(tag); err == nil {
		return decoded
	}
	return tag
}

// tagRandomSongs mirrors genreRandomSongs (see genre.go) for the "Create
// Playlist" action on the AI Tags / My Tags dashboards - same
// randomPlaylistOptions handling, filtered by tag name/source instead of
// genre ID.
func (api *Router) tagRandomSongs() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tagName := tagFromPath(r)
		if tagName == "" {
			http.Error(w, "tag is required", http.StatusBadRequest)
			return
		}
		source := r.URL.Query().Get("source")

		opts := parseRandomPlaylistOptions(r)

		ctx := r.Context()
		candidates, err := api.ds.MediaFile().GetRandom(ctx, model.QueryOptions{
			Filters: And{persistence.SongTagFilter(ctx, tagName, source), Eq{"missing": false}},
			Max:     opts.count * genrePlaylistOverfetchFactor,
		})
		if err != nil {
			_ = rest.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		_ = rest.RespondWithJSON(w, http.StatusOK, buildRandomPlaylist(candidates, opts))
	}
}

func (api *Router) untagSong() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p mediaFileTagPayload
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if p.MediaFileID == "" || p.TagName == "" {
			http.Error(w, "mediaFileId and tagName are required", http.StatusBadRequest)
			return
		}
		if err := api.ds.MediaFileTag().UntagSong(r.Context(), p.MediaFileID, p.TagName); err != nil {
			_ = rest.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		_ = rest.RespondWithJSON(w, http.StatusOK, p)
	}
}
