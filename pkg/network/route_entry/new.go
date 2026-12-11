package route_entry

import "net/netip"

func New(
	destination netip.Prefix,
	gateway netip.Addr,
) *Entry {
	return &Entry{Destination: destination, Gateway: gateway}
}
