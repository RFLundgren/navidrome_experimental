package httpclient

import (
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/navidrome/navidrome/utils/netguard"
)

// alsoBlocked lists prefixes that are not publicly routable but outside netguard's idea of private.
var alsoBlocked = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),     // "this" network
	netip.MustParsePrefix("100.64.0.0/10"), // carrier-grade NAT, also used by Tailscale
}

// NewForUntrustedURL returns a client for podcast URLs, which come from users and third-party feeds.
// Unless allowPrivate is set, it only connects to publicly routable addresses. It is stricter than
// NewExternal, and refuses with the same netguard.ErrPrivateAddress.
func NewForUntrustedURL(timeout time.Duration, allowPrivate bool) *http.Client {
	if allowPrivate {
		return New(timeout)
	}
	return &http.Client{Timeout: timeout, Transport: publicOnlyTransport()}
}

// publicOnlyTransport is shared so requests reuse connections.
var publicOnlyTransport = sync.OnceValue(func() http.RoundTripper {
	return newGuarded(0, checkPublicAddress).Transport
})

func checkPublicAddress(network, address string, c syscall.RawConn) error {
	if err := netguard.DialControl()(network, address, c); err != nil {
		return err
	}
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	ip := ap.Addr().Unmap()
	if !ip.IsGlobalUnicast() || slices.ContainsFunc(alsoBlocked, func(p netip.Prefix) bool { return p.Contains(ip) }) {
		return fmt.Errorf("%w: %s", netguard.ErrPrivateAddress, address)
	}
	return nil
}
