package route_entry

import "net/netip"

type Entry struct {
	Destination netip.Prefix
	Gateway     netip.Addr
}
