package daemon

import (
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/option"
)

func (d *Daemon) addDependency(o *option.Atlas) {
	c := o.Dependency()
	g := peer.New(constant.PrometheusPeer, c.Address(), c, d.logger, d.reporter)
	d.peers = append(d.peers, c)
	d.guards = append(d.guards, g)
	d.service.WithDependency(c, g)
	d.restClock = operation_clock.New(
		constant.RestClock,
		d.service.Rest,
		d.logger,
		d.reporter,
		constant.DependencyInterval)
}
