package probe_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/network"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"net"
)

func (o *Tester) OpenPort() int {
	o.t.Helper()
	l, e := net.Listen(
		constant.StreamNetwork,
		net.JoinHostPort(constant.LocalhostAddressString, "0"),
	)
	assert.FatalOnError(o.t, e)
	o.t.Cleanup(func() { errors.LogClose(l) })

	return network.SplitPort(l.Addr().String())
}
