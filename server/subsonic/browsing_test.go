package subsonic

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/core/auth"
	"github.com/navidrome/navidrome/core/external"
	"github.com/navidrome/navidrome/db"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/persistence"
	"github.com/navidrome/navidrome/persistence/persistencetest"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func contextWithUser(ctx context.Context, userID string, libraryIDs ...int) context.Context {
	libraries := make([]model.Library, len(libraryIDs))
	for i, id := range libraryIDs {
		libraries[i] = model.Library{ID: id, Name: fmt.Sprintf("Test Library %d", id), Path: fmt.Sprintf("/music/library%d", id)}
	}
	user := model.User{
		ID:        userID,
		Libraries: libraries,
	}
	return request.WithUser(ctx, user)
}

var _ = Describe("Browsing", func() {
	var api *Router
	var ctx context.Context
	var ds model.DataStore

	// putArtistPerLibrary stores album artist ar-N in each library N, all granted to user-id.
	putArtistPerLibrary := func() {
		GinkgoHelper()
		putUsers(ctx, ds, model.User{ID: "user-id", UserName: "user-id"})
		for _, id := range persistencetest.SetLibraries(ctx, ds, "/music/library1", "/music/library2", "/music/library3") {
			putAlbumArtists(ctx, ds, id, model.Artist{ID: fmt.Sprintf("ar-%d", id), Name: fmt.Sprintf("Test Artist %d", id)})
		}
	}
	indexedArtistIDs := func(indexes []responses.Index) []string {
		var ids []string
		for _, idx := range indexes {
			for _, a := range idx.Artists {
				ids = append(ids, a.Id)
			}
		}
		return ids
	}
	indexedArtistID3IDs := func(indexes []responses.IndexID3) []string {
		var ids []string
		for _, idx := range indexes {
			for _, a := range idx.Artists {
				ids = append(ids, a.Id)
			}
		}
		return ids
	}

	BeforeEach(func() {
		ctx = GinkgoT().Context()
		ds = persistence.New(db.Db())
		auth.Init(ctx, ds)
		api = &Router{ds: ds}
	})

	// setupPhysicalLibrary stores user-id with access to a library at /music, its root folder, and
	// returns the library together with a context for that user.
	setupPhysicalLibrary := func() (model.Library, context.Context) {
		GinkgoHelper()
		putUsers(ctx, ds, model.User{ID: "user-id", UserName: "user-id"})
		persistencetest.SetLibraries(ctx, ds, "/music")
		lib, err := ds.Library().Get(ctx, model.DefaultLibraryID)
		Expect(err).ToNot(HaveOccurred())
		Expect(ds.Folder().Put(ctx, model.NewFolder(*lib, "."))).To(Succeed())
		return *lib, request.WithUser(ctx, model.User{ID: "user-id", UserName: "user-id", Libraries: model.Libraries{*lib}})
	}
	// putFolder stores the folder at rel and its ancestors, and returns it.
	putFolder := func(lib model.Library, rel string) *model.Folder {
		GinkgoHelper()
		var folder *model.Folder
		parts := strings.Split(rel, "/")
		for i := range parts {
			folder = model.NewFolder(lib, strings.Join(parts[:i+1], "/"))
			Expect(ds.Folder().Put(ctx, folder)).To(Succeed())
		}
		return folder
	}
	// putArtistWithSong stores the artist in library 1, plus a song by them inside the folder.
	putArtistWithSong := func(artist model.Artist, folder *model.Folder) {
		GinkgoHelper()
		persistencetest.PutArtists(ctx, ds, model.DefaultLibraryID, artist)
		persistencetest.PutMediaFiles(ctx, ds, model.MediaFile{
			ID:           "song-" + artist.ID,
			FolderID:     folder.ID,
			Title:        "Song by " + artist.Name,
			Participants: model.Participants{model.RoleArtist: {{Artist: artist}}},
		})
	}

	Describe("GetMusicFolders", func() {
		It("should return all libraries the user has access", func() {
			// Create mock user with libraries
			ctx := contextWithUser(ctx, "user-id", 1, 2, 3)

			// Create request
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/rest/getMusicFolders", nil)
			r = r.WithContext(ctx)

			// Call endpoint
			response, err := api.GetMusicFolders(r)

			// Verify results
			Expect(err).ToNot(HaveOccurred())
			Expect(response).ToNot(BeNil())
			Expect(response.MusicFolders).ToNot(BeNil())
			Expect(response.MusicFolders.Folders).To(HaveLen(3))
			Expect(response.MusicFolders.Folders[0].Name).To(Equal("Test Library 1"))
			Expect(response.MusicFolders.Folders[1].Name).To(Equal("Test Library 2"))
			Expect(response.MusicFolders.Folders[2].Name).To(Equal("Test Library 3"))
		})
	})

	Describe("GetIndexes", func() {
		It("should expose physical top-level folders when Subsonic folder browsing is enabled", func() {
			oldFolderBrowsing := conf.Server().Subsonic.FolderBrowsing
			conf.Update(func(o *conf.Options) { o.Subsonic.FolderBrowsing = true })
			DeferCleanup(func() { conf.Update(func(o *conf.Options) { o.Subsonic.FolderBrowsing = oldFolderBrowsing }) })

			lib, ctx := setupPhysicalLibrary()
			rock := putFolder(lib, "Rock")
			game := putFolder(lib, "Game")
			putFolder(lib, "Game/Final Fantasy")

			r := httptest.NewRequest("GET", "/rest/getIndexes?musicFolderId=1", nil).WithContext(ctx)
			response, err := api.GetIndexes(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(response.Indexes).ToNot(BeNil())

			var entries []string
			var ids []string
			for _, index := range response.Indexes.Index {
				for _, entry := range index.Artists {
					entries = append(entries, entry.Name)
					ids = append(ids, entry.Id)
				}
			}
			Expect(entries).To(ConsistOf("Game", "Rock"))
			Expect(ids).To(ConsistOf(game.ID, rock.ID))
			Expect(entries).ToNot(ContainElement("Final Fantasy"))
		})

		It("should keep the legacy artist index when Subsonic folder browsing is disabled", func() {
			oldFolderBrowsing := conf.Server().Subsonic.FolderBrowsing
			conf.Update(func(o *conf.Options) { o.Subsonic.FolderBrowsing = false })
			DeferCleanup(func() { conf.Update(func(o *conf.Options) { o.Subsonic.FolderBrowsing = oldFolderBrowsing }) })

			_, ctx := setupPhysicalLibrary()
			putAlbumArtists(ctx, ds, model.DefaultLibraryID, model.Artist{ID: "artist-1", Name: "Test Artist"})

			r := httptest.NewRequest("GET", "/rest/getIndexes?musicFolderId=1", nil).WithContext(ctx)
			response, err := api.GetIndexes(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(response.Indexes).ToNot(BeNil())
			var names []string
			for _, index := range response.Indexes.Index {
				for _, entry := range index.Artists {
					names = append(names, entry.Name)
				}
			}
			Expect(names).To(ContainElement("Test Artist"))
		})

		It("should validate user access to the specified musicFolderId", func() {
			putArtistPerLibrary()
			// Create mock user with access to library 1 only
			ctx = contextWithUser(ctx, "user-id", 1)

			// Create request with musicFolderId=2 (not accessible)
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/rest/getIndexes?musicFolderId=2", nil)
			r = r.WithContext(ctx)

			// Call endpoint
			response, err := api.GetIndexes(r)

			// Should return error due to lack of access
			Expect(err).To(HaveOccurred())
			Expect(response).To(BeNil())
		})

		It("should default to first accessible library when no musicFolderId specified", func() {
			putArtistPerLibrary()
			// Create mock user with access to libraries 2 and 3
			ctx = contextWithUser(ctx, "user-id", 2, 3)

			// Create request without musicFolderId
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/rest/getIndexes", nil)
			r = r.WithContext(ctx)

			// Call endpoint
			response, err := api.GetIndexes(r)

			// Should succeed and use first accessible library (2)
			Expect(err).ToNot(HaveOccurred())
			Expect(response).ToNot(BeNil())
			Expect(response.Indexes).ToNot(BeNil())
			Expect(indexedArtistIDs(response.Indexes.Index)).To(ConsistOf("ar-2", "ar-3"))
		})
	})

	Describe("GetArtistInfo", func() {
		It("should return an empty response for physical folder IDs", func() {
			lib, ctx := setupPhysicalLibrary()
			game := putFolder(lib, "Game")

			r := httptest.NewRequest("GET", "/rest/getArtistInfo?id="+game.ID, nil).WithContext(ctx)
			response, err := api.GetArtistInfo(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(response).ToNot(BeNil())
			Expect(response.ArtistInfo).ToNot(BeNil())
			Expect(response.ArtistInfo.Biography).To(BeEmpty())
			Expect(response.ArtistInfo.SimilarArtist).To(BeEmpty())
		})
	})

	Describe("Physical folder artist mapping", func() {
		It("should map an artist-named folder to the real artist", func() {
			lib, ctx := setupPhysicalLibrary()
			folder := putFolder(lib, "Rock/Tyketto")
			putArtistWithSong(model.Artist{ID: "artist-tyketto", Name: "Tyketto"}, folder)

			artistID, err := api.artistIDForPhysicalFolder(ctx, *folder)

			Expect(err).ToNot(HaveOccurred())
			Expect(artistID).To(Equal("artist-tyketto"))
		})

		It("should not map a category folder just because artists exist", func() {
			lib, ctx := setupPhysicalLibrary()
			folder := putFolder(lib, "Game")
			putArtistWithSong(model.Artist{ID: "artist-moby", Name: "Moby"}, putFolder(lib, "Electronic/Moby"))

			artistID, err := api.artistIDForPhysicalFolder(ctx, *folder)

			Expect(err).ToNot(HaveOccurred())
			Expect(artistID).To(BeEmpty())
		})

		It("should require the matching artist to have content in the folder subtree", func() {
			lib, ctx := setupPhysicalLibrary()
			folder := putFolder(lib, "Game")
			// The artist exists but has no song anywhere in the folder.
			persistencetest.PutArtists(ctx, ds, model.DefaultLibraryID, model.Artist{ID: "artist-game", Name: "Game"})

			artistID, err := api.artistIDForPhysicalFolder(ctx, *folder)

			Expect(err).ToNot(HaveOccurred())
			Expect(artistID).To(BeEmpty())
		})

		It("should expose a resolved artist folder as an artist to DSub", func() {
			lib, ctx := setupPhysicalLibrary()
			ctx = request.WithPlayer(ctx, model.Player{Client: "DSub"})
			folder := putFolder(lib, "Pop/A-Ha")
			putArtistWithSong(model.Artist{ID: "artist-aha", Name: "a-ha"}, folder)
			// The artist's own SongCount comes from the scanner's aggregate "total" stats.
			_, err := db.Db().ExecContext(ctx, `UPDATE library_artist SET stats = ? WHERE artist_id = ?`,
				`{"total": {"m": 42, "a": 1, "s": 0}}`, "artist-aha")
			Expect(err).ToNot(HaveOccurred())

			child := childFromFolder(ctx, *folder)
			api.applyPhysicalArtistMetadata(ctx, *folder, &child)

			Expect(child.ArtistId).To(Equal("artist-aha"))
			Expect(child.SongCount).To(Equal(int32(42)))
			Expect(child.Parent).To(BeEmpty())
			Expect(child.Artist).To(BeEmpty())
		})

		It("should reject ambiguous same-name artist matches", func() {
			lib, ctx := setupPhysicalLibrary()
			folder := putFolder(lib, "Rock/Same Name")
			putArtistWithSong(model.Artist{ID: "artist-one", Name: "Same Name"}, folder)
			putArtistWithSong(model.Artist{ID: "artist-two", Name: "Same Name"}, folder)

			artistID, err := api.artistIDForPhysicalFolder(ctx, *folder)

			Expect(err).ToNot(HaveOccurred())
			Expect(artistID).To(BeEmpty())
		})
	})

	Describe("GetArtists", func() {
		It("should validate user access to the specified musicFolderId", func() {
			putArtistPerLibrary()
			// Create mock user with access to library 1 only
			ctx = contextWithUser(ctx, "user-id", 1)

			// Create request with musicFolderId=3 (not accessible)
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/rest/getArtists?musicFolderId=3", nil)
			r = r.WithContext(ctx)

			// Call endpoint
			response, err := api.GetArtists(r)

			// Should return error due to lack of access
			Expect(err).To(HaveOccurred())
			Expect(response).To(BeNil())
		})

		It("should default to first accessible library when no musicFolderId specified", func() {
			putArtistPerLibrary()
			// Create mock user with access to libraries 1 and 2
			ctx = contextWithUser(ctx, "user-id", 1, 2)

			// Create request without musicFolderId
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/rest/getArtists", nil)
			r = r.WithContext(ctx)

			// Call endpoint
			response, err := api.GetArtists(r)

			// Should succeed and use first accessible library (1)
			Expect(err).ToNot(HaveOccurred())
			Expect(response).ToNot(BeNil())
			Expect(response.Artist).ToNot(BeNil())
			Expect(indexedArtistID3IDs(response.Artist.Index)).To(ConsistOf("ar-1", "ar-2"))
		})
	})

	Describe("GetAlbumInfo", func() {
		It("emits image URLs when the album artwork is unresolved", func() {
			api.provider = &fakeInfoProvider{album: &model.Album{ID: "al-1"}}
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/rest/getAlbumInfo?id=al-1", nil)
			resp, err := api.GetAlbumInfo(r)
			Expect(err).ToNot(HaveOccurred())
			Expect(resp.AlbumInfo.SmallImageUrl).ToNot(BeEmpty())
			Expect(resp.AlbumInfo.LargeImageUrl).ToNot(BeEmpty())
		})
		It("omits image URLs when the album artwork is known absent", func() {
			api.provider = &fakeInfoProvider{album: &model.Album{ID: "al-1", ImageAbsent: true}}
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/rest/getAlbumInfo?id=al-1", nil)
			resp, err := api.GetAlbumInfo(r)
			Expect(err).ToNot(HaveOccurred())
			Expect(resp.AlbumInfo.SmallImageUrl).To(BeEmpty())
			Expect(resp.AlbumInfo.MediumImageUrl).To(BeEmpty())
			Expect(resp.AlbumInfo.LargeImageUrl).To(BeEmpty())
		})
	})

	Describe("GetArtistInfo", func() {
		It("emits image URLs when the artist artwork is unresolved", func() {
			api.provider = &fakeInfoProvider{artist: &model.Artist{ID: "ar-1"}}
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/rest/getArtistInfo?id=ar-1", nil)
			resp, err := api.GetArtistInfo(r)
			Expect(err).ToNot(HaveOccurred())
			Expect(resp.ArtistInfo.SmallImageUrl).ToNot(BeEmpty())
		})
		It("omits image URLs when the artist artwork is known absent", func() {
			api.provider = &fakeInfoProvider{artist: &model.Artist{ID: "ar-1", ImageAbsent: true}}
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/rest/getArtistInfo?id=ar-1", nil)
			resp, err := api.GetArtistInfo(r)
			Expect(err).ToNot(HaveOccurred())
			Expect(resp.ArtistInfo.SmallImageUrl).To(BeEmpty())
			Expect(resp.ArtistInfo.MediumImageUrl).To(BeEmpty())
			Expect(resp.ArtistInfo.LargeImageUrl).To(BeEmpty())
		})
	})

	Describe("similar artists not in the library", func() {
		BeforeEach(func() {
			api.provider = &fakeInfoProvider{artist: &model.Artist{ID: "ar-1", SimilarArtists: model.Artists{
				{ID: "ar-2", Name: "In Library"},
				{Name: "Not In Library"},
			}}}
		})

		It("GetArtistInfo omits the artistImageUrl only for the artist not in the library", func() {
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/rest/getArtistInfo?id=ar-1&includeNotPresent=true", nil)
			resp, err := api.GetArtistInfo(r)
			Expect(err).ToNot(HaveOccurred())
			Expect(resp.ArtistInfo.SimilarArtist).To(HaveLen(2))
			Expect(resp.ArtistInfo.SimilarArtist[0].ArtistImageUrl).ToNot(BeEmpty())
			Expect(resp.ArtistInfo.SimilarArtist[1].Id).To(Equal("-1"))
			Expect(resp.ArtistInfo.SimilarArtist[1].CoverArt).To(BeEmpty())
			Expect(resp.ArtistInfo.SimilarArtist[1].ArtistImageUrl).To(BeEmpty())
		})

		It("GetArtistInfo2 omits the artistImageUrl only for the artist not in the library", func() {
			r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/rest/getArtistInfo2?id=ar-1&includeNotPresent=true", nil)
			resp, err := api.GetArtistInfo2(r)
			Expect(err).ToNot(HaveOccurred())
			Expect(resp.ArtistInfo2.SimilarArtist).To(HaveLen(2))
			Expect(resp.ArtistInfo2.SimilarArtist[0].ArtistImageUrl).ToNot(BeEmpty())
			Expect(resp.ArtistInfo2.SimilarArtist[1].Id).To(Equal("-1"))
			Expect(resp.ArtistInfo2.SimilarArtist[1].CoverArt).To(BeEmpty())
			Expect(resp.ArtistInfo2.SimilarArtist[1].ArtistImageUrl).To(BeEmpty())
		})
	})
})

type fakeInfoProvider struct {
	external.Provider
	album  *model.Album
	artist *model.Artist
}

func (f *fakeInfoProvider) UpdateAlbumInfo(context.Context, string) (*model.Album, error) {
	return f.album, nil
}

func (f *fakeInfoProvider) UpdateArtistInfo(context.Context, string, int, bool) (*model.Artist, error) {
	return f.artist, nil
}
