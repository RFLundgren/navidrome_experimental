package httpclient_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/navidrome/navidrome/utils/httpclient"
	"github.com/navidrome/navidrome/utils/netguard"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("NewForUntrustedURL", func() {
	var server *httptest.Server
	var requests int

	BeforeEach(func() {
		requests = 0
		server = httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			requests++
		}))
		DeferCleanup(server.Close)
	})

	It("never reaches a server on a private address", func() {
		_, err := httpclient.NewForUntrustedURL(time.Second, false).Get(server.URL)
		Expect(err).To(MatchError(netguard.ErrPrivateAddress))
		Expect(requests).To(BeZero())
	})

	It("checks the resolved address, not the host name", func() {
		byName := strings.Replace(server.URL, "127.0.0.1", "localhost", 1)
		_, err := httpclient.NewForUntrustedURL(time.Second, false).Get(byName)
		Expect(err).To(MatchError(netguard.ErrPrivateAddress))
		Expect(requests).To(BeZero())
	})

	It("connects when private networks are allowed", func() {
		resp, err := httpclient.NewForUntrustedURL(time.Second, true).Get(server.URL)
		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Body.Close()).To(Succeed())
		Expect(requests).To(Equal(1))
	})
})
