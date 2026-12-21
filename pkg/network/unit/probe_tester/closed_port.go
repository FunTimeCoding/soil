package probe_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/network"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"net"
)

func (o *Tester) ClosedPort() int {
	o.t.Helper()
	l, e := net.Listen(
		constant.StreamNetwork,
		net.JoinHostPort(constant.LocalhostAddressString, "0"),
	)
	assert.NoError(o.t, e)
	result := network.SplitPort(l.Addr().String())
	assert.NoError(o.t, l.Close())

	return result
}
