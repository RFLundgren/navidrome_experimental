package e2e

import (
	"net/http/httptest"
	"net/url"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Smart Playlist Endpoints", Ordered, func() {
	const beatles = `{"all":[{"is":{"artist":"The Beatles"}}],"sort":"title","order":"asc"}`
	var id string
	var other model.User
	var total int64

	BeforeAll(func() {
		setupTestDB()
		other = createUser("smart-other", "smartother", "Other", false)
	})

	It("previews rules without saving anything", func() {
		resp := doReq("previewSmartPlaylist", "rules", beatles)
		Expect(resp.Status).To(Equal(responses.StatusOK))
		total = resp.SmartPlaylistPreview.SongCount
		Expect(total).To(BeNumerically(">", 1))
		Expect(resp.SmartPlaylistPreview.Song).To(HaveLen(int(total)))
		Expect(resp.SmartPlaylistPreview.Song[0].Artist).To(Equal("The Beatles"))

		resp = doReq("previewSmartPlaylist", "rules", beatles, "count", "1")
		Expect(resp.SmartPlaylistPreview.SongCount).To(Equal(total))
		Expect(resp.SmartPlaylistPreview.Song).To(HaveLen(1))

		Expect(doReq("getPlaylists").Playlists.Playlist).To(BeEmpty())
	})

	It("rejects missing, malformed and unknown rules", func() {
		Expect(doReq("previewSmartPlaylist").Error.Code).To(Equal(responses.ErrorMissingParameter))
		Expect(doReq("previewSmartPlaylist", "rules", "{nope").Status).To(Equal(responses.StatusFailed))
		unknown := `{"all":[{"is":{"nosuchfield":"x"}}]}`
		Expect(doReq("previewSmartPlaylist", "rules", unknown).Error.Message).To(ContainSubstring("nosuchfield"))
		Expect(doReq("saveSmartPlaylist", "name", "Bad", "rules", unknown).Status).To(Equal(responses.StatusFailed))
		Expect(doReq("saveSmartPlaylist", "rules", beatles).Error.Code).To(Equal(responses.ErrorMissingParameter))
		Expect(doReq("saveSmartPlaylist", "name", "No rules").Error.Code).To(Equal(responses.ErrorMissingParameter))
		Expect(doReq("getPlaylists").Playlists.Playlist).To(BeEmpty())
	})

	It("creates a smart playlist, filled straight away, from a form POST", func() {
		form := url.Values{"name": {"Fab"}, "comment": {"Four"}, "group": {"Sixties"}, "rules": {beatles}}
		w := httptest.NewRecorder()
		r := buildPostReq(adminUser, "saveSmartPlaylist", form.Encode())
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		router.ServeHTTP(w, r)
		resp := parseJSONResponse(w)
		Expect(resp.Status).To(Equal(responses.StatusOK))
		id = resp.SmartPlaylist.Id
		Expect(id).ToNot(BeEmpty())
		Expect(resp.SmartPlaylist.Name).To(Equal("Fab"))
		Expect(resp.SmartPlaylist.Comment).To(Equal("Four"))
		Expect(resp.SmartPlaylist.Group).To(Equal("Sixties"))
		Expect(resp.SmartPlaylist.SongCount).To(BeEquivalentTo(total))
		Expect(resp.SmartPlaylist.Synced).To(BeFalse())
		Expect(resp.SmartPlaylist.Rules).To(MatchJSON(beatles))

		list := doReq("getPlaylists").Playlists.Playlist
		Expect(list).To(HaveLen(1))
		Expect(list[0].Readonly).To(BeTrue())
		Expect(list[0].SmartEditable).To(BeTrue())
	})

	It("changes only what was sent", func() {
		limited := `{"any":[{"is":{"artist":"The Beatles"}}],"limit":1}`
		resp := doReq("saveSmartPlaylist", "playlistId", id, "rules", limited)
		Expect(resp.Status).To(Equal(responses.StatusOK))
		Expect(resp.SmartPlaylist.Name).To(Equal("Fab"))
		Expect(resp.SmartPlaylist.Comment).To(Equal("Four"))
		Expect(resp.SmartPlaylist.Group).To(Equal("Sixties"))
		Expect(resp.SmartPlaylist.SongCount).To(BeEquivalentTo(1))

		resp = doReq("saveSmartPlaylist", "playlistId", id, "name", "Fab One", "comment", "", "public", "true", "group", "")
		Expect(resp.Status).To(Equal(responses.StatusOK))

		resp = doReq("getSmartPlaylist", "id", id)
		Expect(resp.SmartPlaylist.Name).To(Equal("Fab One"))
		Expect(resp.SmartPlaylist.Comment).To(BeEmpty())
		Expect(resp.SmartPlaylist.Public).To(BeTrue())
		Expect(resp.SmartPlaylist.Group).To(BeEmpty())
		Expect(resp.SmartPlaylist.Rules).To(MatchJSON(limited))
	})

	It("keeps other users out, even when the playlist is public", func() {
		Expect(doReqWithUser(other, "getSmartPlaylist", "id", id).Error.Code).To(Equal(responses.ErrorAuthorizationFail))
		resp := doReqWithUser(other, "saveSmartPlaylist", "playlistId", id, "name", "Mine now")
		Expect(resp.Error.Code).To(Equal(responses.ErrorAuthorizationFail))
		list := doReqWithUser(other, "getPlaylists").Playlists.Playlist
		Expect(list).To(HaveLen(1))
		Expect(list[0].SmartEditable).To(BeFalse())
	})

	It("never turns a normal playlist into a smart one", func() {
		normal := doReq("createPlaylist", "name", "Normal").Playlist
		Expect(normal.SmartEditable).To(BeFalse())
		Expect(doReq("saveSmartPlaylist", "playlistId", normal.Id, "rules", beatles).Status).To(Equal(responses.StatusFailed))
		Expect(doReq("getSmartPlaylist", "id", normal.Id).Status).To(Equal(responses.StatusFailed))
		Expect(doReq("getSmartPlaylist", "id", "nope").Error.Code).To(Equal(responses.ErrorDataNotFound))
	})
})
