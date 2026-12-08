package artwork

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/conf/configtest"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/tests"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The cover URL comes from a third-party RSS feed, so it must never reach local files or the
// server's own network.
var _ = Describe("podcast channel artwork", func() {
	var ds *tests.MockDataStore
	var secret string

	BeforeEach(func() {
		DeferCleanup(configtest.SetupConfig())
		ds = &tests.MockDataStore{}
		secret = filepath.Join(GinkgoT().TempDir(), "secret.txt")
		Expect(os.WriteFile(secret, []byte("not for you"), 0600)).To(Succeed())
	})

	resolve := func(coverURL string) resolution {
		repo := tests.CreateMockedPodcastChannelRepo()
		repo.Data["pc1"] = &model.PodcastChannel{ID: "pc1", CoverArtUrl: coverURL}
		ds.MockedPodcastChannel = repo
		res, err := newResolver(ds, nil, nil, nil).resolve(context.Background(),
			model.ArtworkQueueItem{ItemKind: "pc", ItemID: "pc1"})
		Expect(err).ToNot(HaveOccurred())
		if res.reader != nil {
			DeferCleanup(res.reader.Close)
		}
		return res
	}

	It("does not open a local path given as the cover URL", func() {
		Expect(resolve(secret).reader).To(BeNil())
	})

	It("does not open a file: URL given as the cover URL", func() {
		u := url.URL{Scheme: "file", Path: filepath.ToSlash(secret)}
		if filepath.VolumeName(secret) != "" {
			// On Windows the drive letter would become part of u.Path and fail to open anyway.
			u.Path = filepath.ToSlash(secret[len(filepath.VolumeName(secret)):])
		}
		Expect(resolve(u.String()).reader).To(BeNil())
	})

	Context("with a cover hosted on a private address", func() {
		var coverURL string

		BeforeEach(func() {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte("image bytes"))
			}))
			DeferCleanup(srv.Close)
			coverURL = srv.URL
		})

		It("refuses to fetch it", func() {
			res := resolve(coverURL)
			Expect(res.reader).To(BeNil())
			Expect(res.extErr).To(HaveOccurred())
		})

		It("fetches it when private networks are allowed", func() {
			conf.Server.Podcasts.AllowPrivateNetworks = true
			res := resolve(coverURL)
			Expect(res.reader).ToNot(BeNil())
			Expect(io.ReadAll(res.reader)).To(Equal([]byte("image bytes")))
		})
	})
})
