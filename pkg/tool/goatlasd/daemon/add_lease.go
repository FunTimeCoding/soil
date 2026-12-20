package daemon

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/lease_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/option"
	gopnsensedConstant "github.com/funtimecoding/soil/pkg/tool/gopnsensed/constant"
)

func (d *Daemon) addLease(o *option.Atlas) {
	c := o.Lease()
	g := peer.New(
		gopnsensedConstant.Identity.Name(),
		c.Address(),
		c,
		d.logger,
		d.reporter,
	)
	d.peers = append(d.peers, c)
	d.guards = append(d.guards, g)
	d.lease = lease_collector.New(c, g)
}
