package artwork

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/utils/httpclient"
	"github.com/navidrome/navidrome/utils/netguard"
	"golang.org/x/net/html"
)

const (
	// radioUserAgent names the client, as the Radio Browser directory asks callers to.
	radioUserAgent = "NavidromeExperimental/1.0 (radio station logos)"
	// radioMaxDocument bounds a directory answer or a home page.
	radioMaxDocument = 1 << 20
	// radioMaxCandidates bounds the images tried from any one source.
	radioMaxCandidates = 5
)

// Variables so that tests can stand in a local server for the public directory and web.
var (
	radioBrowserURL    = "https://de1.api.radio-browser.info"
	newRadioHTTPClient = func() *http.Client { return httpclient.NewForUntrustedURL(imageFetchTimeout, false) }
)

// resolveRadio serves an uploaded image if there is one, then looks for the station's logo in the
// Radio Browser directory and on its home page. Like other remote fetches it happens only in the
// background worker, never while a request waits.
func (r *resolver) resolveRadio(ctx context.Context, radioID string) (resolution, error) {
	radio, err := r.ds.Radio().Get(ctx, radioID)
	if err != nil {
		return resolution{}, err
	}
	upload, ok := resolveLocalFile(radio.UploadedImagePath(), "upload")
	if ok || upload.localError || r.ext == nil || !conf.Server().EnableExternalServices {
		return upload, nil
	}

	s := &radioLogoSearch{gate: r.ext.gate, client: newRadioHTTPClient()}
	for _, query := range radioBrowserQueries(radio) {
		if res, ok := s.try(ctx, "radiobrowser", s.directoryIcons(ctx, query)); ok {
			return res, nil
		}
	}
	if res, ok := s.try(ctx, "homepage", s.homePageIcons(ctx, radio.HomePageUrl)); ok {
		return res, nil
	}
	// A fault leaves the station to be retried later; otherwise it has no logo to be found.
	return resolution{extErr: s.err}, nil
}

// radioBrowserQueries finds the station by stream address first, which is exact, then by name.
func radioBrowserQueries(radio *model.Radio) []string {
	var queries []string
	// A stream address with a password in it is not something to send to a third party.
	if u, ok := webURL(radio.StreamUrl); ok && u.User == nil {
		queries = append(queries, "/json/stations/byurl?url="+url.QueryEscape(radio.StreamUrl))
	}
	if name := strings.TrimSpace(radio.Name); name != "" {
		queries = append(queries, "/json/stations/search?nameExact=true&hidebroken=true"+
			"&order=clickcount&reverse=true&limit=5&name="+url.QueryEscape(name))
	}
	return queries
}

type radioLogoSearch struct {
	gate   gateFunc
	client *http.Client
	err    error // the last transient fault seen
}

func (s *radioLogoSearch) note(err error) {
	if isTransientExternal(err) {
		s.err = err
	}
}

// try returns the first candidate that downloads and decodes as an image.
func (s *radioLogoSearch) try(ctx context.Context, source string, candidates []string) (resolution, bool) {
	var tried []string
	for _, candidate := range candidates {
		u, ok := webURL(candidate)
		if !ok || slices.Contains(tried, candidate) {
			continue
		}
		if tried = append(tried, candidate); len(tried) > radioMaxCandidates {
			break
		}
		// Gated per host, so that one dead site does not stop lookups on the others.
		reader, path, err := s.gate("radio:"+u.Host, func() (io.ReadCloser, string, error) {
			data, err := s.fetch(ctx, u, maxImageBytes())
			if err != nil {
				return nil, "", err
			}
			// Favicons are often ICO or SVG, which cannot be shown; move on to the next one.
			if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
				return nil, "", model.ErrNotFound
			}
			return io.NopCloser(bytes.NewReader(data)), u.String(), nil
		})
		if reader != nil {
			return resolution{reader: reader, source: ExternalPrefix + source, sourcePath: path}, true
		}
		s.note(err)
	}
	return resolution{}, false
}

// fetch downloads u. An address that is missing or must not be reached is ErrNotFound.
func (s *radioLogoSearch) fetch(ctx context.Context, u *url.URL, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, model.ErrNotFound
	}
	req.Header.Set("User-Agent", radioUserAgent)
	resp, err := s.client.Do(req)
	if errors.Is(err, netguard.ErrPrivateAddress) {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return nil, model.ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: %s", u.Redacted(), resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

// directoryIcons returns the logos Radio Browser lists for the stations matching query.
func (s *radioLogoSearch) directoryIcons(ctx context.Context, query string) []string {
	u, ok := webURL(radioBrowserURL + query)
	if !ok {
		return nil
	}
	var icons []string
	_, _, err := s.gate("radiobrowser", func() (io.ReadCloser, string, error) {
		data, err := s.fetch(ctx, u, radioMaxDocument)
		if err != nil {
			return nil, "", err
		}
		var stations []struct {
			Favicon string `json:"favicon"`
		}
		if err := json.Unmarshal(data, &stations); err != nil {
			return nil, "", fmt.Errorf("reading the Radio Browser answer: %w", err)
		}
		for _, station := range stations {
			icons = append(icons, station.Favicon)
		}
		return nil, "", nil
	})
	s.note(err)
	return icons
}

// homePageIcons returns the images a station's home page offers for itself, best first.
func (s *radioLogoSearch) homePageIcons(ctx context.Context, homePage string) []string {
	u, ok := webURL(homePage)
	if !ok {
		return nil
	}
	var icons []string
	_, _, err := s.gate("radio:"+u.Host, func() (io.ReadCloser, string, error) {
		data, err := s.fetch(ctx, u, radioMaxDocument)
		if err != nil {
			return nil, "", err
		}
		icons = pageIcons(u, data)
		return nil, "", nil
	})
	s.note(err)
	return icons
}

// pageIcons lists a page's apple-touch-icons, then its other icons, then its og:image, as
// absolute addresses.
func pageIcons(base *url.URL, page []byte) []string {
	var touch, icons, social []string
	add := func(list *[]string, ref string) {
		if u, err := base.Parse(strings.TrimSpace(ref)); err == nil && ref != "" {
			*list = append(*list, u.String())
		}
	}
	tokens := html.NewTokenizer(bytes.NewReader(page))
	for tokens.Next() != html.ErrorToken {
		token := tokens.Token()
		attrs := map[string]string{}
		for _, a := range token.Attr {
			attrs[a.Key] = a.Val
		}
		switch token.Data {
		case "link":
			rel := strings.Fields(strings.ToLower(attrs["rel"]))
			switch {
			case slices.ContainsFunc(rel, func(v string) bool { return strings.HasPrefix(v, "apple-touch-icon") }):
				add(&touch, attrs["href"])
			case slices.Contains(rel, "icon"):
				add(&icons, attrs["href"])
			}
		case "meta":
			if strings.EqualFold(attrs["property"], "og:image") {
				add(&social, attrs["content"])
			}
		}
	}
	return slices.Concat(touch, icons, social)
}

func webURL(raw string) (*url.URL, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, false
	}
	return u, true
}
