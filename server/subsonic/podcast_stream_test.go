package subsonic

import (
	"context"
	"net/http"
	"net/http/httptest"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/utils/httpclient"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("proxyPodcastEnclosure", func() {
	It("does not relay a response from a private address", func() {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("internal data"))
		}))
		DeferCleanup(srv.Close)
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/rest/stream", nil)

		err := proxyPodcastEnclosure(context.Background(), w, r, &model.PodcastEpisode{EnclosureUrl: srv.URL})

		Expect(err).To(MatchError(httpclient.ErrPrivateAddress))
		Expect(w.Body.String()).To(BeEmpty())
	})
})
