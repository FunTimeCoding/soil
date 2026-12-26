package gooutpostd

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/tool/gooutpostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gooutpostd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gooutpostd/option"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func Run(
	x context.Context,
	o *option.Outpost,
	i face.Instrument,
) {
	r := i.Reporter()
	t := i.Recorder()
	d := daemon.New(o.Home, r, t)
	m := metric.New()
	c := lifecycle.New(i.Logger())
	c.WithServer(
		server.New(
			constant.Identity,
			&o.Web,
			r,
			func(g *guard.Mux) {
				d.Mount(g)
			},
		).WithMiddleware(m.Traffic, web.RecoveryMiddleware(r)).WithProtected(),
	)

	if o.Metric.Address != "" {
		c.WithServer(server.New(constant.Identity, &o.Metric, r, m.Mount))
	}

	c.Serve(x)
}
