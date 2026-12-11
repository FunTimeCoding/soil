package route_table

import (
	"github.com/funtimecoding/soil/pkg/network/route_entry"
	"net/netip"
)

func (t *Table) Gateway(a netip.Addr) (netip.Addr, bool) {
	var best *route_entry.Entry

	for _, e := range t.entries {
		if !e.Destination.Contains(a) {
			continue
		}

		if best == nil || e.Destination.Bits() > best.Destination.Bits() {
			best = e
		}
	}

	if best == nil || !best.Gateway.IsValid() {
		return netip.Addr{}, false
	}

	return best.Gateway, true
}
