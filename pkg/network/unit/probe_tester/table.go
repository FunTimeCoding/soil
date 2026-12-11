package probe_tester

import (
	"github.com/funtimecoding/soil/pkg/network/route_entry"
	"github.com/funtimecoding/soil/pkg/network/route_table"
	"net/netip"
)

func (o *Tester) Table() *route_table.Table {
	o.t.Helper()

	return route_table.New(
		route_entry.New(
			netip.MustParsePrefix("0.0.0.0/0"),
			netip.MustParseAddr("198.51.100.1"),
		),
		route_entry.New(netip.MustParsePrefix("198.51.100.0/24"), netip.Addr{}),
		route_entry.New(
			netip.MustParsePrefix("203.0.113.0/24"),
			netip.MustParseAddr("198.51.100.9"),
		),
	)
}
