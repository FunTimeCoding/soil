package probe

import (
	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
	"net/netip"
)

func echoKind(a netip.Addr) (string, int, icmp.Type, icmp.Type) {
	if a.Is4() || a.Is4In6() {
		return "udp4", 1, ipv4.ICMPTypeEcho, ipv4.ICMPTypeEchoReply
	}

	return "udp6", 58, ipv6.ICMPTypeEchoRequest, ipv6.ICMPTypeEchoReply
}
