package artwork

import (
	"context"
	"io"
	"net/url"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/utils/httpclient"
)

// resolvePodcastChannel serves an admin-uploaded channel image if present, falling back to the
// feed's own <itunes:image>/<image> URL - so a subscribed channel without a manual override still
// shows real cover art instead of a placeholder. The remote fetch is worker-only (r.ext == nil for
// a synchronous request), matching resolvePlaylist's ExternalImageURL handling: a request never
// blocks on an outbound fetch to a feed host, only the background worker does.
func (r *resolver) resolvePodcastChannel(ctx context.Context, channelID string) (resolution, error) {
	channel, err := r.ds.PodcastChannel().Get(ctx, channelID)
	if err != nil {
		return resolution{}, err
	}
	if res, ok := resolveLocalFile(channel.UploadedImagePath(), "upload"); ok || res.localError {
		return res, nil
	}
	if r.ext == nil {
		return resolution{}, nil
	}
	// The URL comes from a third-party feed: only fetch it over http(s), never read it as a local
	// path, and don't let it reach the server's own network.
	remoteImg, err := url.Parse(channel.CoverArtUrl)
	if err != nil || (remoteImg.Scheme != "http" && remoteImg.Scheme != "https") {
		return resolution{}, nil //nolint:nilerr // an unusable URL just means the channel has no image
	}
	sf := func() (io.ReadCloser, string, error) {
		hc := httpclient.NewForUntrustedURL(imageFetchTimeout, conf.Server().Podcasts.AllowPrivateNetworks)
		return fetchImage(ctx, hc, remoteImg)
	}
	if res, ok, err := resolveExternalStep(r.ext.gate, "external", sf); ok {
		return res, nil
	} else if err != nil {
		return resolution{extErr: err}, nil //nolint:nilerr // a fetch failure is a soft "no image, retry later", not a resolution error
	}
	return resolution{}, nil
}
