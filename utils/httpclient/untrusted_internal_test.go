package httpclient

import (
	"net"

	"github.com/navidrome/navidrome/utils/netguard"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = DescribeTable("checkPublicAddress",
	func(host string, allowed bool) {
		err := checkPublicAddress("tcp", net.JoinHostPort(host, "80"), nil)
		if allowed {
			Expect(err).ToNot(HaveOccurred())
		} else {
			Expect(err).To(MatchError(netguard.ErrPrivateAddress))
		}
	},
	Entry("public IPv4", "93.184.216.34", true),
	Entry("public IPv6", "2606:2800:220:1:248:1893:25c8:1946", true),
	Entry("loopback", "127.0.0.1", false),
	Entry("IPv6 loopback", "::1", false),
	Entry("unspecified", "0.0.0.0", false),
	Entry(`"this" network`, "0.1.2.3", false),
	Entry("10/8", "10.0.0.5", false),
	Entry("172.16/12", "172.16.0.5", false),
	Entry("192.168/16", "192.168.1.1", false),
	Entry("cloud metadata", "169.254.169.254", false),
	Entry("carrier-grade NAT", "100.100.100.200", false),
	Entry("multicast", "224.0.0.1", false),
	Entry("broadcast", "255.255.255.255", false),
	Entry("IPv6 unique local", "fd00::1", false),
	Entry("IPv6 link local", "fe80::1", false),
	Entry("IPv4-mapped private", "::ffff:192.168.1.1", false),
)
