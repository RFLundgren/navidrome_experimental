package nativeapi

import (
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/go-chi/chi/v5"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("tagFromPath", func() {
	DescribeTable("returns the tag the client asked for",
		func(path, expected string) {
			var tag string
			router := chi.NewRouter()
			router.Get("/{tag}/randomSongs", func(_ http.ResponseWriter, r *http.Request) {
				tag = tagFromPath(r)
			})

			router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(GinkgoT().Context(), http.MethodGet, path, nil))

			Expect(tag).To(Equal(expected))
		},
		Entry("an escaped colon, as the web UI sends it", "/mood%3Achill/randomSongs", "mood:chill"),
		Entry("a plain colon", "/mood:chill/randomSongs", "mood:chill"),
		Entry("an escaped slash", "/genre%3Ahip-hop%2Frap/randomSongs", "genre:hip-hop/rap"),
		Entry("a space", "/road%20trip/randomSongs", "road trip"),
		Entry("a literal percent sign", "/"+url.PathEscape("100%25")+"/randomSongs", "100%25"),
	)
})
