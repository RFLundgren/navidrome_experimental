package subsonic

import (
	"net/http"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/server/subsonic/responses"
)

func (api *Router) GetOpenSubsonicExtensions(_ *http.Request) (*responses.Subsonic, error) {
	response := newResponse()
	extensions := responses.OpenSubsonicExtensions{
		{Name: "transcodeOffset", Versions: []int32{1}},
		{Name: "formPost", Versions: []int32{1}},
		{Name: "songLyrics", Versions: []int32{1, 2}},
		{Name: "indexBasedQueue", Versions: []int32{1}},
		{Name: "transcoding", Versions: []int32{1}},
		{Name: "playbackReport", Versions: []int32{1}},
		{Name: "topSongsByArtistId", Versions: []int32{1}},
		{Name: "apiKeyAuthentication", Versions: []int32{1}},
		{Name: "smartPlaylists", Versions: []int32{1}},
	}
	if conf.Server().Subsonic.PlaylistGroups {
		extensions = append(extensions, responses.OpenSubsonicExtension{
			Name: "playlistGroups", Versions: []int32{1},
		})
	}
	if conf.Server().Subsonic.CirqueConnect {
		extensions = append(extensions, responses.OpenSubsonicExtension{
			Name: "cirqueConnect", Versions: []int32{1, 2},
		})
	}
	if conf.Server().Subsonic.LyricsSearch {
		extensions = append(extensions, responses.OpenSubsonicExtension{
			Name: "lyricsSearch", Versions: []int32{1},
		})
	}
	if api.sonic != nil && api.sonic.HasProvider() {
		extensions = append(extensions, responses.OpenSubsonicExtension{
			Name: "sonicSimilarity", Versions: []int32{1},
		})
	}
	response.OpenSubsonicExtensions = &extensions
	return response, nil
}
