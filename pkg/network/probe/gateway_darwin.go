//go:build darwin

package probe

import (
	"github.com/funtimecoding/soil/pkg/network/route_entry"
	"github.com/funtimecoding/soil/pkg/network/route_table"
	"golang.org/x/net/route"
	"net/netip"
	"syscall"
)

func gateway(a netip.Addr) (netip.Addr, bool) {
	family := syscall.AF_INET

	if a.Is6() && !a.Is4In6() {
		family = syscall.AF_INET6
	}

	b, e := route.FetchRIB(family, route.RIBTypeRoute, 0)

	if e != nil {
		return netip.Addr{}, false
	}

	messages, f := route.ParseRIB(route.RIBTypeRoute, b)

	if f != nil {
		return netip.Addr{}, false
	}

	var entries []*route_entry.Entry

	for _, m := range messages {
		r, okay := m.(*route.RouteMessage)

		if !okay || len(r.Addrs) <= syscall.RTAX_NETMASK {
			continue
		}

		destination, valid := routeAddress(r.Addrs[syscall.RTAX_DST])

		if !valid {
			continue
		}

		bits := destination.BitLen()

		if r.Flags&syscall.RTF_HOST == 0 {
			bits = maskBits(r.Addrs[syscall.RTAX_NETMASK])
		}

		next, _ := routeAddress(r.Addrs[syscall.RTAX_GATEWAY])
		entries = append(
			entries,
			route_entry.New(netip.PrefixFrom(destination, bits), next),
		)
	}

	return route_table.New(entries...).Gateway(a.Unmap())
}
