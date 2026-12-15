package artwork

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("radio artwork", func() {
	// The client used outside tests.
	guarded := newRadioHTTPClient

	var ds model.DataStore
	var ctx context.Context
	var server *httptest.Server
	var pages map[string]string
	var requests []string
	var logo string

	BeforeEach(func() {
		conf.Update(func(o *conf.Options) { o.EnableExternalServices = true })
		ctx = asAdmin(GinkgoT().Context())
		ds = newTestDS(ctx)
		logo = string(generateJPEG(GinkgoTB(), 64, 64, 80))
		pages = map[string]string{}
		requests = nil
		server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			requests = append(requests, req.URL.Path)
			Expect(req.Header.Get("User-Agent")).To(Equal(radioUserAgent))
			key := req.URL.Path
			if q := req.URL.Query(); q.Has("url") {
				key += "?url"
			} else if q.Has("name") {
				key += "?name"
			}
			body, ok := pages[key]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			if body == "boom" {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte(body))
		}))
		DeferCleanup(server.Close)

		oldURL, oldClient := radioBrowserURL, newRadioHTTPClient
		radioBrowserURL = server.URL
		newRadioHTTPClient = server.Client
		DeferCleanup(func() { radioBrowserURL, newRadioHTTPClient = oldURL, oldClient })
	})

	station := func(icon string) string { return `[{"favicon":"` + server.URL + icon + `"}]` }

	resolve := func(radio model.Radio) resolution {
		radio.ID, radio.StreamUrl = "rd1", "http://stream.example/live"
		if radio.Name == "" {
			radio.Name = "Test FM"
		}
		Expect(ds.Radio().Put(ctx, &radio)).To(Succeed())
		res, err := newResolver(ds, nil, nil, nil).resolve(ctx,
			model.ArtworkQueueItem{ItemKind: model.KindRadioArtwork.Prefix(), ItemID: "rd1"})
		Expect(err).ToNot(HaveOccurred())
		if res.reader != nil {
			DeferCleanup(res.reader.Close)
		}
		return res
	}
	expectLogo := func(res resolution, source, path string) {
		GinkgoHelper()
		Expect(res.source).To(Equal("external:" + source))
		Expect(res.sourcePath).To(Equal(server.URL + path))
		Expect(io.ReadAll(res.reader)).To(Equal([]byte(logo)))
		Expect(res.extErr).ToNot(HaveOccurred())
	}

	It("takes the directory's logo for the stream address", func() {
		pages["/json/stations/byurl?url"] = station("/logo.jpg")
		pages["/logo.jpg"] = logo

		expectLogo(resolve(model.Radio{}), "radiobrowser", "/logo.jpg")
	})

	It("searches by name when the stream address is unknown", func() {
		pages["/json/stations/byurl?url"] = "[]"
		pages["/json/stations/search?name"] = station("/logo.jpg")
		pages["/logo.jpg"] = logo

		expectLogo(resolve(model.Radio{}), "radiobrowser", "/logo.jpg")
	})

	It("falls back to the home page, preferring its touch icon", func() {
		pages["/home"] = `<html><head>
			<meta property="og:image" content="/social.jpg">
			<link rel="shortcut icon" href="/small.jpg">
			<link rel="apple-touch-icon" href="/touch.jpg">
		</head></html>`
		pages["/touch.jpg"], pages["/small.jpg"], pages["/social.jpg"] = logo, logo, logo

		expectLogo(resolve(model.Radio{HomePageUrl: server.URL + "/home"}), "homepage", "/touch.jpg")
	})

	It("skips icons it cannot show", func() {
		pages["/json/stations/byurl?url"] = station("/favicon.ico")
		pages["/favicon.ico"] = "not an image"
		pages["/home"] = `<link rel="icon" href="logo.svg"><meta property="og:image" content="social.jpg">`
		pages["/logo.svg"] = "<svg/>"
		pages["/social.jpg"] = logo

		expectLogo(resolve(model.Radio{HomePageUrl: server.URL + "/home"}), "homepage", "/social.jpg")
	})

	It("settles absent when there is no logo anywhere", func() {
		pages["/json/stations/byurl?url"] = "[]"
		pages["/json/stations/search?name"] = `[{"favicon":""}]`

		res := resolve(model.Radio{HomePageUrl: server.URL + "/missing"})

		Expect(res.reader).To(BeNil())
		Expect(res.extErr).ToNot(HaveOccurred())
	})

	It("asks to retry later when a lookup fails", func() {
		pages["/json/stations/byurl?url"] = "boom"

		res := resolve(model.Radio{})

		Expect(res.reader).To(BeNil())
		Expect(res.extErr).To(HaveOccurred())
	})

	It("never fetches from a private address", func() {
		pages["/home"] = `<link rel="icon" href="/logo.jpg">`
		pages["/logo.jpg"] = logo
		newRadioHTTPClient = guarded

		res := resolve(model.Radio{HomePageUrl: server.URL + "/home"})

		Expect(res.reader).To(BeNil())
		Expect(res.extErr).ToNot(HaveOccurred())
		Expect(requests).To(BeEmpty())
	})

	It("looks nothing up when external services are disabled", func() {
		conf.Update(func(o *conf.Options) { o.EnableExternalServices = false })

		Expect(resolve(model.Radio{}).reader).To(BeNil())
		Expect(requests).To(BeEmpty())
	})

	It("looks nothing up while a request is waiting", func() {
		Expect(ds.Radio().Put(ctx, &model.Radio{ID: "rd1", Name: "Test FM", StreamUrl: "http://stream.example/live"})).To(Succeed())

		res, err := newLocalResolver(ds, nil).resolve(ctx,
			model.ArtworkQueueItem{ItemKind: model.KindRadioArtwork.Prefix(), ItemID: "rd1"})

		Expect(err).ToNot(HaveOccurred())
		Expect(res.reader).To(BeNil())
		Expect(requests).To(BeEmpty())
	})

	It("does not send a stream address containing a password", func() {
		queries := radioBrowserQueries(&model.Radio{Name: "Private", StreamUrl: "http://me:secret@stream.example/live"})

		Expect(queries).To(HaveLen(1))
		Expect(strings.Join(queries, " ")).ToNot(ContainSubstring("secret"))
	})
})
