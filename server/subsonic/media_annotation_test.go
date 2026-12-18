package subsonic

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/navidrome/navidrome/core/scrobbler"
	"github.com/navidrome/navidrome/db"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/persistence"
	"github.com/navidrome/navidrome/persistence/persistencetest"
	"github.com/navidrome/navidrome/server/events"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	"github.com/navidrome/navidrome/utils/slice"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("MediaAnnotationController", func() {
	var router *Router
	var ds model.DataStore
	var playTracker *fakePlayTracker
	var eventBroker *fakeEventBroker
	var ctx context.Context

	var userCtx context.Context

	// putOwnedPlaylist stores u1's playlist pl-1, which the specs annotate as u1.
	putOwnedPlaylist := func() {
		GinkgoHelper()
		owner := model.User{ID: "u1", UserName: "u1"}
		putUsers(ctx, ds, owner)
		userCtx = request.WithUser(ctx, owner)
		Expect(ds.Playlist().Put(userCtx, &model.Playlist{ID: "pl-1", Name: "My Playlist", OwnerID: "u1"})).To(Succeed())
	}
	storedPlaylist := func() *model.Playlist {
		GinkgoHelper()
		pls, err := ds.Playlist().Get(userCtx, "pl-1")
		Expect(err).ToNot(HaveOccurred())
		return pls
	}

	BeforeEach(func() {
		ctx = GinkgoT().Context()
		ds = persistence.New(db.Db())
		playTracker = &fakePlayTracker{}
		eventBroker = &fakeEventBroker{}
		router = New(ds, nil, nil, nil, nil, nil, nil, eventBroker, nil, playTracker, nil, nil, nil, nil, nil, nil, nil, nil)
	})

	Describe("Scrobble", func() {
		It("submit all scrobbles with only the id", func() {
			// Back-date the baseline so the assertion still passes on platforms
			// with millisecond clock resolution (e.g. Windows).
			submissionTime := time.Now().Add(-time.Second)
			r := newGetRequest("id=12", "id=34")

			_, err := router.Scrobble(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(playTracker.Submissions).To(HaveLen(2))
			Expect(playTracker.Submissions[0].Timestamp).To(BeTemporally(">", submissionTime))
			Expect(playTracker.Submissions[0].TrackID).To(Equal("12"))
			Expect(playTracker.Submissions[1].Timestamp).To(BeTemporally(">", submissionTime))
			Expect(playTracker.Submissions[1].TrackID).To(Equal("34"))
		})

		It("submit all scrobbles with respective times", func() {
			time1 := time.Now().Add(-20 * time.Minute)
			t1 := time1.UnixMilli()
			time2 := time.Now().Add(-10 * time.Minute)
			t2 := time2.UnixMilli()
			r := newGetRequest("id=12", "id=34", fmt.Sprintf("time=%d", t1), fmt.Sprintf("time=%d", t2))

			_, err := router.Scrobble(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(playTracker.Submissions).To(HaveLen(2))
			Expect(playTracker.Submissions[0].Timestamp).To(BeTemporally("~", time1))
			Expect(playTracker.Submissions[0].TrackID).To(Equal("12"))
			Expect(playTracker.Submissions[1].Timestamp).To(BeTemporally("~", time2))
			Expect(playTracker.Submissions[1].TrackID).To(Equal("34"))
		})

		It("checks if number of ids match number of times", func() {
			r := newGetRequest("id=12", "id=34", "time=1111")

			_, err := router.Scrobble(r)

			Expect(err).To(HaveOccurred())
			Expect(playTracker.Submissions).To(BeEmpty())
		})

		Context("with a mix of music and podcast episode ids", func() {
			var notifier *fakePodcastNotifier
			var listener model.User

			// podReq builds a request from a regular user subscribed to the episode's channel, the
			// only podcast episodes a non-admin can see.
			podReq := func(queryParams ...string) *http.Request {
				r := newGetRequest(queryParams...)
				return r.WithContext(request.WithUser(r.Context(), listener))
			}

			BeforeEach(func() {
				notifier = &fakePodcastNotifier{}
				router.podcastNotifier = notifier
				Expect(ds.PodcastChannel().Put(ctx, &model.PodcastChannel{ID: "ch1", Title: "My Channel", Url: "https://example.com/feed.xml"})).To(Succeed())
				listener = model.User{ID: "listener", UserName: "listener"}
				putUsers(ctx, ds, listener)
				Expect(ds.PodcastSubscription().Put(ctx, &model.PodcastSubscription{ID: "sub1", ChannelID: "ch1", UserID: listener.ID})).To(Succeed())
				Expect(ds.PodcastEpisode().Put(ctx, &model.PodcastEpisode{ID: "ep1", ChannelID: "ch1", Title: "Episode One", Guid: "guid-ep1", EnclosureUrl: "https://example.com/ep1.mp3"})).To(Succeed())
			})

			It("routes the podcast id to the podcast notifier instead of the music scrobbler", func() {
				r := podReq("id=12", "id=ep1")

				_, err := router.Scrobble(r)

				Expect(err).ToNot(HaveOccurred())
				Expect(playTracker.Submissions).To(HaveLen(1))
				Expect(playTracker.Submissions[0].TrackID).To(Equal("12"))
				Expect(notifier.Played).To(HaveLen(1))
				Expect(notifier.Played[0].Episode.ID).To(Equal("ep1"))
				Expect(notifier.Played[0].ChannelTitle).To(Equal("My Channel"))
			})

			It("does not count an episode again once it has been played", func() {
				_, err := router.Scrobble(podReq("id=ep1"))
				Expect(err).ToNot(HaveOccurred())
				_, err = router.Scrobble(podReq("id=ep1"))
				Expect(err).ToNot(HaveOccurred())

				episode, err := ds.PodcastEpisode().Get(request.WithUser(ctx, listener), "ep1")
				Expect(err).ToNot(HaveOccurred())
				Expect(episode.PlayCount).To(Equal(int64(1)))
				Expect(notifier.Played).To(HaveLen(1))
			})

			It("submits nothing to the music scrobbler when every id is a podcast episode", func() {
				r := podReq("id=ep1")

				_, err := router.Scrobble(r)

				Expect(err).ToNot(HaveOccurred())
				Expect(playTracker.Submissions).To(BeEmpty())
				Expect(notifier.Played).To(HaveLen(1))
			})
		})

		Context("submission=false", func() {
			var req *http.Request
			BeforeEach(func() {
				persistencetest.PutMediaFiles(ctx, ds, model.MediaFile{ID: "12"})
				ctx = request.WithPlayer(ctx, model.Player{ID: "player-1"})
				req = newGetRequest("id=12", "submission=false")
				req = req.WithContext(ctx)
			})

			It("does not scrobble", func() {
				_, err := router.Scrobble(req)

				Expect(err).ToNot(HaveOccurred())
				Expect(playTracker.Submissions).To(BeEmpty())
			})

			It("registers a NowPlaying via ReportPlayback", func() {
				_, err := router.Scrobble(req)

				Expect(err).ToNot(HaveOccurred())
				Expect(playTracker.ReportedPlayback).To(HaveLen(1))
				Expect(playTracker.ReportedPlayback[0].MediaId).To(Equal("12"))
				Expect(playTracker.ReportedPlayback[0].State).To(Equal(scrobbler.StatePlaying))
				Expect(playTracker.ReportedPlayback[0].ClientId).To(Equal("player-1"))
			})
		})
	})

	Describe("UserTags (AI) / MyTags (human) source isolation", func() {
		var tagCtx context.Context

		// tagReq builds a request from the admin who wrote every tag: AI tags are shared admin
		// data, My Tags belong to whoever wrote them.
		tagReq := func(queryParams ...string) *http.Request {
			r := newGetRequest(queryParams...)
			return r.WithContext(request.WithUser(r.Context(), model.User{ID: "admin-1", UserName: "admin", IsAdmin: true}))
		}

		BeforeEach(func() {
			admin := model.User{ID: "admin-1", UserName: "admin", IsAdmin: true}
			putUsers(ctx, ds, admin)
			tagCtx = request.WithUser(ctx, admin)

			persistencetest.PutMediaFiles(tagCtx, ds, model.MediaFile{ID: "ai-song"}, model.MediaFile{ID: "user-song"})

			// Same tag name ("rock") applied by both sources, on different songs -
			// exercises that neither family leaks into the other's results.
			tagRepo := ds.MediaFileTag()
			Expect(tagRepo.TagSong(tagCtx, "ai-song", "rock", model.MediaFileTagSourceAI)).To(Succeed())
			Expect(tagRepo.TagSong(tagCtx, "user-song", "rock", model.MediaFileTagSourceUser)).To(Succeed())
			Expect(tagRepo.TagSong(tagCtx, "user-song", "workout", model.MediaFileTagSourceUser)).To(Succeed())
		})

		It("GetAllUserTags only returns AI-sourced tag names", func() {
			r := tagReq()
			resp, err := router.GetAllUserTags(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp.UserTags.Tag).To(ConsistOf("rock"))
		})

		It("GetAllUserTags leaves counts out unless withCounts is set", func() {
			resp, err := router.GetAllUserTags(tagReq())

			Expect(err).ToNot(HaveOccurred())
			Expect(resp.UserTagCounts).To(BeNil())
		})

		It("GetAllUserTags with withCounts=true adds AI-only song counts", func() {
			resp, err := router.GetAllUserTags(tagReq("withCounts=true"))

			Expect(err).ToNot(HaveOccurred())
			Expect(resp.UserTagCounts).ToNot(BeNil())
			Expect(resp.UserTagCounts.Tag).To(HaveLen(1))
			Expect(resp.UserTagCounts.Tag[0].Name).To(Equal("rock"))
			Expect(resp.UserTagCounts.Tag[0].SongCount).To(Equal(int32(1)))
		})

		It("GetAllMyTags with withCounts=true adds user-only song counts", func() {
			resp, err := router.GetAllMyTags(tagReq("withCounts=true"))

			Expect(err).ToNot(HaveOccurred())
			Expect(resp.UserTagCounts).To(BeNil())
			Expect(resp.MyTagCounts).ToNot(BeNil())
			names := make([]string, 0, len(resp.MyTagCounts.Tag))
			for _, c := range resp.MyTagCounts.Tag {
				names = append(names, c.Name)
				Expect(c.SongCount).To(Equal(int32(1)))
			}
			Expect(names).To(ConsistOf("rock", "workout"))
		})

		It("GetAllMyTags only returns user-sourced tag names", func() {
			r := tagReq()
			resp, err := router.GetAllMyTags(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp.UserTags).To(BeNil())
			Expect(resp.MyTags.Tag).To(ConsistOf("rock", "workout"))
		})

		It("GetSongsByUserTag for a name used in both sources only returns the AI-tagged song", func() {
			r := tagReq("tag=rock")
			resp, err := router.GetSongsByUserTag(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp.SongsByUserTag.Songs).To(HaveLen(1))
			Expect(resp.SongsByUserTag.Songs[0].Id).To(Equal("ai-song"))
		})

		It("GetSongsByMyTag for a name used in both sources only returns the user-tagged song", func() {
			r := tagReq("tag=rock")
			resp, err := router.GetSongsByMyTag(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp.SongsByMyTag).ToNot(BeNil())
			Expect(resp.SongsByMyTag.Songs).To(HaveLen(1))
			Expect(resp.SongsByMyTag.Songs[0].Id).To(Equal("user-song"))
		})

		It("GetAllMyTags returns a valid empty response, not an error, when there are no user tags", func() {
			Expect(ds.MediaFileTag().UntagSong(tagCtx, "user-song", "rock")).To(Succeed())
			Expect(ds.MediaFileTag().UntagSong(tagCtx, "user-song", "workout")).To(Succeed())
			r := tagReq()
			resp, err := router.GetAllMyTags(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp.MyTags).ToNot(BeNil())
			Expect(resp.MyTags.Tag).To(BeEmpty())
		})

		It("GetSongsByMyTag returns a valid empty response, not an error, for an unknown tag", func() {
			r := tagReq("tag=does-not-exist")
			resp, err := router.GetSongsByMyTag(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp.SongsByMyTag).ToNot(BeNil())
			Expect(resp.SongsByMyTag.Songs).To(BeEmpty())
		})

		It("GetSongsByMyTag requires the tag parameter", func() {
			r := tagReq()
			_, err := router.GetSongsByMyTag(r)

			Expect(err).To(HaveOccurred())
		})
	})

	Describe("GetSongsByUserTag paging", func() {
		var adminCtx context.Context

		BeforeEach(func() {
			admin := model.User{ID: "admin-1", UserName: "admin", IsAdmin: true}
			putUsers(ctx, ds, admin)
			adminCtx = request.WithUser(ctx, admin)

			// Stored out of ID order, so a sorted page cannot pass by accident.
			for _, id := range []string{"s3", "s1", "s5", "s2", "s4"} {
				persistencetest.PutMediaFiles(adminCtx, ds, model.MediaFile{ID: id})
				Expect(ds.MediaFileTag().TagSong(adminCtx, id, "mood:calm", model.MediaFileTagSourceAI)).To(Succeed())
			}
		})

		get := func(params ...string) *responses.SongsByTag {
			GinkgoHelper()
			r := newGetRequest(append([]string{"tag=mood:calm"}, params...)...)
			resp, err := router.GetSongsByUserTag(r.WithContext(request.WithUser(r.Context(), model.User{ID: "admin-1", IsAdmin: true})))
			Expect(err).ToNot(HaveOccurred())
			return resp.SongsByUserTag
		}
		ids := func(songs *responses.SongsByTag) []string {
			return slice.Map(songs.Songs, func(c responses.Child) string { return c.Id })
		}

		It("returns every match, without totalCount, when no paging parameter is given", func() {
			res := get()

			Expect(ids(res)).To(ConsistOf("s1", "s2", "s3", "s4", "s5"))
			Expect(res.TotalCount).To(BeNil())
		})

		It("limits the number of songs with count", func() {
			res := get("count=2")

			Expect(ids(res)).To(Equal([]string{"s1", "s2"}))
			Expect(res.TotalCount).To(HaveValue(BeEquivalentTo(5)))
		})

		It("skips songs with offset", func() {
			res := get("offset=3")

			Expect(ids(res)).To(Equal([]string{"s4", "s5"}))
			Expect(res.TotalCount).To(HaveValue(BeEquivalentTo(5)))
		})

		It("pages through every match once", func() {
			var all []string
			for offset := 0; offset < 5; offset += 2 {
				all = append(all, ids(get("count=2", fmt.Sprintf("offset=%d", offset)))...)
			}

			Expect(all).To(Equal([]string{"s1", "s2", "s3", "s4", "s5"}))
		})

		It("returns a random sample of the matches", func() {
			res := get("count=3", "random=true")

			Expect(res.Songs).To(HaveLen(3))
			Expect(res.TotalCount).To(HaveValue(BeEquivalentTo(5)))
			Expect([]string{"s1", "s2", "s3", "s4", "s5"}).To(ContainElements(ids(res)))
			Expect(ids(res)).To(HaveExactElements(Not(BeEmpty()), Not(BeEmpty()), Not(BeEmpty())))
		})

		It("samples different songs on different calls", func() {
			seen := map[string]bool{}
			for range 100 {
				seen[ids(get("count=1", "random=true"))[0]] = true
			}

			Expect(len(seen)).To(BeNumerically(">", 1))
		})

		It("returns no songs, but the total, for an offset past the end", func() {
			res := get("offset=10", "count=2")

			Expect(res.Songs).To(BeEmpty())
			Expect(res.TotalCount).To(HaveValue(BeEquivalentTo(5)))
		})

		It("returns no songs, but the total, for count=0", func() {
			res := get("count=0")

			Expect(res.Songs).To(BeEmpty())
			Expect(res.TotalCount).To(HaveValue(BeEquivalentTo(5)))
		})

		It("counts a song once when two admins gave it the tag", func() {
			other := model.User{ID: "admin-2", UserName: "admin2", IsAdmin: true}
			putUsers(ctx, ds, other)
			Expect(ds.MediaFileTag().TagSong(request.WithUser(ctx, other), "s1", "mood:calm", model.MediaFileTagSourceAI)).To(Succeed())

			Expect(get("count=10").TotalCount).To(HaveValue(BeEquivalentTo(5)))
		})

		It("does not count a tagged song that no longer exists", func() {
			Expect(ds.MediaFileTag().TagSong(adminCtx, "gone", "mood:calm", model.MediaFileTagSourceAI)).To(Succeed())

			Expect(get("count=10").TotalCount).To(HaveValue(BeEquivalentTo(5)))
		})

		It("loads more songs than fit in one query", func() {
			DeferCleanup(func(size int) { songIDBatchSize = size }, songIDBatchSize)
			songIDBatchSize = 2

			Expect(ids(get())).To(ConsistOf("s1", "s2", "s3", "s4", "s5"))
			Expect(ids(get("count=5"))).To(Equal([]string{"s1", "s2", "s3", "s4", "s5"}))
		})
	})

	Describe("ReportPlayback", func() {
		It("returns error when mediaId is missing", func() {
			r := newGetRequest("mediaType=song", "positionMs=0", "state=playing")
			_, err := router.ReportPlayback(r)
			Expect(err).To(HaveOccurred())
		})

		It("returns error when mediaType is missing", func() {
			r := newGetRequest("mediaId=123", "positionMs=0", "state=playing")
			_, err := router.ReportPlayback(r)
			Expect(err).To(HaveOccurred())
		})

		It("returns error when positionMs is missing", func() {
			r := newGetRequest("mediaId=123", "mediaType=song", "state=playing")
			_, err := router.ReportPlayback(r)
			Expect(err).To(HaveOccurred())
		})

		It("returns error when state is missing", func() {
			r := newGetRequest("mediaId=123", "mediaType=song", "positionMs=0")
			_, err := router.ReportPlayback(r)
			Expect(err).To(HaveOccurred())
		})

		It("returns error for invalid state value", func() {
			r := newGetRequest("mediaId=123", "mediaType=song", "positionMs=0", "state=invalid")
			_, err := router.ReportPlayback(r)
			Expect(err).To(HaveOccurred())
		})

		It("returns error for negative positionMs", func() {
			r := newGetRequest("mediaId=123", "mediaType=song", "positionMs=-1", "state=playing")
			_, err := router.ReportPlayback(r)
			Expect(err).To(HaveOccurred())
		})

		It("returns error for NaN playbackRate", func() {
			r := newGetRequest("mediaId=123", "mediaType=song", "positionMs=0", "state=playing", "playbackRate=NaN")
			_, err := router.ReportPlayback(r)
			Expect(err).To(HaveOccurred())
		})

		It("returns error for Inf playbackRate", func() {
			r := newGetRequest("mediaId=123", "mediaType=song", "positionMs=0", "state=playing", "playbackRate=Inf")
			_, err := router.ReportPlayback(r)
			Expect(err).To(HaveOccurred())
		})

		It("returns error for negative playbackRate", func() {
			r := newGetRequest("mediaId=123", "mediaType=song", "positionMs=0", "state=playing", "playbackRate=-1.0")
			_, err := router.ReportPlayback(r)
			Expect(err).To(HaveOccurred())
		})

		It("returns error for zero playbackRate", func() {
			r := newGetRequest("mediaId=123", "mediaType=song", "positionMs=0", "state=playing", "playbackRate=0")
			_, err := router.ReportPlayback(r)
			Expect(err).To(HaveOccurred())
		})

		It("accepts mediaType=podcast without error", func() {
			r := newGetRequest("mediaId=123", "mediaType=podcast", "positionMs=0", "state=playing")
			ctx := request.WithPlayer(r.Context(), model.Player{ID: "p1"})
			r = r.WithContext(ctx)
			resp, err := router.ReportPlayback(r)
			Expect(err).ToNot(HaveOccurred())
			Expect(resp.Status).To(Equal(responses.StatusOK))
		})

		It("defaults playbackRate to 1.0 and ignoreScrobble to false", func() {
			r := newGetRequest("mediaId=123", "mediaType=song", "positionMs=5000", "state=playing")
			ctx := request.WithPlayer(r.Context(), model.Player{ID: "p1"})
			r = r.WithContext(ctx)
			_, err := router.ReportPlayback(r)
			Expect(err).ToNot(HaveOccurred())
			Expect(playTracker.ReportedPlayback).To(HaveLen(1))
			Expect(playTracker.ReportedPlayback[0].PlaybackRate).To(Equal(1.0))
			Expect(playTracker.ReportedPlayback[0].IgnoreScrobble).To(BeFalse())
			Expect(playTracker.ReportedPlayback[0].ClientId).To(Equal("p1"))
			Expect(playTracker.ReportedPlayback[0].ClientName).To(BeEmpty())
		})
	})

	Describe("Star/Unstar playlists", func() {
		BeforeEach(func() {
			putOwnedPlaylist()
		})

		It("stars a playlist by dispatching to the Playlist repo", func() {
			r := newGetRequest("id=pl-1").WithContext(userCtx)

			_, err := router.Star(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(storedPlaylist().Starred).To(BeTrue())
		})

		It("unstars a playlist by dispatching to the Playlist repo", func() {
			Expect(ds.Playlist().SetStar(userCtx, true, "pl-1")).To(Succeed())
			r := newGetRequest("id=pl-1").WithContext(userCtx)

			_, err := router.Unstar(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(storedPlaylist().Starred).To(BeFalse())
		})
	})

	Describe("SetRating playlists", func() {
		BeforeEach(func() {
			putOwnedPlaylist()
		})

		It("rates a playlist by dispatching to the Playlist repo", func() {
			r := newGetRequest("id=pl-1", "rating=4").WithContext(userCtx)

			_, err := router.SetRating(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(storedPlaylist().Rating).To(Equal(4))
		})
	})

	Describe("SetRating range validation", func() {
		BeforeEach(func() {
			putOwnedPlaylist()
		})

		DescribeTable("rejects ratings outside the 0-5 range allowed by the Subsonic spec",
			func(rating string) {
				_, err := router.SetRating(newGetRequest("id=pl-1", "rating=4").WithContext(userCtx))
				Expect(err).ToNot(HaveOccurred())

				r := newGetRequest("id=pl-1", "rating="+rating).WithContext(userCtx)

				_, err = router.SetRating(r)

				Expect(err).To(MatchError(errSubsonic))
				var subErr subError
				Expect(errors.As(err, &subErr)).To(BeTrue())
				Expect(subErr.code).To(Equal(responses.ErrorGeneric))
				Expect(storedPlaylist().Rating).To(Equal(4))
			},
			Entry("above maximum", "6"),
			Entry("well above maximum", "1000"),
			Entry("negative", "-3"),
			// These wrap to 0 and 5 when narrowed to a 32-bit int.
			Entry("2^32 (wraps to 0 on 32-bit)", "4294967296"),
			Entry("2^32+5 (wraps to 5 on 32-bit)", "4294967301"),
		)

		DescribeTable("accepts ratings inside the 0-5 range",
			func(rating int) {
				if rating == 0 {
					Expect(ds.Playlist().SetRating(userCtx, 4, "pl-1")).To(Succeed())
				}
				r := newGetRequest("id=pl-1", fmt.Sprintf("rating=%d", rating)).WithContext(userCtx)

				_, err := router.SetRating(r)

				Expect(err).ToNot(HaveOccurred())
				Expect(storedPlaylist().Rating).To(Equal(rating))
			},
			Entry("zero clears the rating", 0),
			Entry("middle of the range", 3),
			Entry("maximum", 5),
		)
	})

	Describe("Star with an unresolvable id", func() {
		It("skips the id without broadcasting an empty (wildcard) refresh", func() {
			r := newGetRequest("id=does-not-exist")

			_, err := router.Star(r)

			Expect(err).ToNot(HaveOccurred())
			Expect(eventBroker.Events).To(BeEmpty())
		})
	})
})

type fakePlayTracker struct {
	Submissions      []scrobbler.Submission
	ReportedPlayback []scrobbler.ReportPlaybackParams
	Error            error
}

func (f *fakePlayTracker) GetNowPlaying(_ context.Context) ([]scrobbler.PlaybackSession, error) {
	return nil, f.Error
}

func (f *fakePlayTracker) Submit(_ context.Context, submissions []scrobbler.Submission) error {
	if f.Error != nil {
		return f.Error
	}
	f.Submissions = append(f.Submissions, submissions...)
	return nil
}

func (f *fakePlayTracker) ReportPlayback(_ context.Context, params scrobbler.ReportPlaybackParams) error {
	if f.Error != nil {
		return f.Error
	}
	f.ReportedPlayback = append(f.ReportedPlayback, params)
	return nil
}

var _ scrobbler.PlayTracker = (*fakePlayTracker)(nil)

type podcastPlayedCall struct {
	Username     string
	PlayerName   string
	Source       string
	Episode      *model.PodcastEpisode
	ChannelTitle string
}

type fakePodcastNotifier struct {
	Played []podcastPlayedCall
}

func (f *fakePodcastNotifier) DispatchPodcastPlayed(_ context.Context, username, playerName, source string, episode *model.PodcastEpisode, channelTitle string) {
	f.Played = append(f.Played, podcastPlayedCall{
		Username:     username,
		PlayerName:   playerName,
		Source:       source,
		Episode:      episode,
		ChannelTitle: channelTitle,
	})
}

var _ PodcastPlayNotifier = (*fakePodcastNotifier)(nil)

type fakeEventBroker struct {
	http.Handler
	Events []events.Event
}

func (f *fakeEventBroker) SendMessage(_ context.Context, event events.Event) {
	f.Events = append(f.Events, event)
}

func (f *fakeEventBroker) SendBroadcastMessage(_ context.Context, event events.Event) {
	f.Events = append(f.Events, event)
}

var _ events.Broker = (*fakeEventBroker)(nil)
