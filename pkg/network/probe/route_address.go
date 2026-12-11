//go:build darwin

package probe

import (
	"golang.org/x/net/route"
	"net/netip"
)

func routeAddress(a route.Addr) (netip.Addr, bool) {
	switch v := a.(type) {
	case *route.Inet4Addr:
		return netip.AddrFrom4(v.IP), true
	case *route.Inet6Addr:
		return netip.AddrFrom16(v.IP), true
	default:
		return netip.Addr{}, false
	}
}
