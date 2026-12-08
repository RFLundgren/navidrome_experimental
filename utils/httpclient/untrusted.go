package httpclient

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"syscall"
	"time"
)

// ErrPrivateAddress is returned when a request for an untrusted URL would connect to an address
// that is not publicly routable.
var ErrPrivateAddress = errors.New("connection to a private network address is not allowed")

// Not publicly routable, but not covered by netip.Addr's own predicates.
var nonPublicPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),     // "this" network
	netip.MustParsePrefix("100.64.0.0/10"), // carrier-grade NAT, also used by Tailscale
}

// NewForUntrustedURL returns a client for URLs supplied by users or by third-party content, such as
// podcast feeds. Unless allowPrivate is set, it only connects to publicly routable addresses.
func NewForUntrustedURL(timeout time.Duration, allowPrivate bool) *http.Client {
	if allowPrivate {
		return New(timeout)
	}
	return &http.Client{Timeout: timeout, Transport: publicOnlyTransport()}
}

var publicOnlyTransport = sync.OnceValue(func() http.RoundTripper {
	t := http.DefaultTransport.(*http.Transport).Clone()
	// A proxy would connect on our behalf, out of reach of the address check.
	t.Proxy = nil
	t.DialContext = (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second, Control: checkPublicAddress}).DialContext
	return NewTransport(t)
})

// checkPublicAddress runs after name resolution, before each connection attempt, so it also covers
// redirects and host names that change their answer between lookups.
func checkPublicAddress(_, address string, _ syscall.RawConn) error {
	addr, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	if !isPublic(addr.Addr()) {
		return fmt.Errorf("%w: %s", ErrPrivateAddress, addr.Addr())
	}
	return nil
}

func isPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	return !slices.ContainsFunc(nonPublicPrefixes, func(p netip.Prefix) bool { return p.Contains(ip) })
}
