package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/network/route_table"
	"github.com/funtimecoding/soil/pkg/network/unit/probe_tester"
	"net/netip"
	"testing"
)

func TestRouteTableLongestPrefixGateway(t *testing.T) {
	g, okay := probe_tester.New(t).Table().Gateway(
		netip.MustParseAddr("203.0.113.42"),
	)
	assert.True(t, okay)
	assert.String(t, "198.51.100.9", g.String())
}

func TestRouteTableDefaultGateway(t *testing.T) {
	g, okay := probe_tester.New(t).Table().Gateway(
		netip.MustParseAddr("192.0.2.99"),
	)
	assert.True(t, okay)
	assert.String(t, "198.51.100.1", g.String())
}

func TestRouteTableOnLinkWithoutGateway(t *testing.T) {
	_, okay := probe_tester.New(t).Table().Gateway(
		netip.MustParseAddr("198.51.100.17"),
	)
	assert.False(t, okay)
}

func TestRouteTableEmptyWithoutGateway(t *testing.T) {
	_, okay := route_table.New().Gateway(netip.MustParseAddr("192.0.2.99"))
	assert.False(t, okay)
}
