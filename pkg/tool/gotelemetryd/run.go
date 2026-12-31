package gotelemetryd

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/option"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func Run(
	x context.Context,
	o *option.Telemetry,
	i face.Instrument,
) {
	r := i.Reporter()
	l := i.Logger()
	m := metric.New()
	d := daemon.New(x, o, l, r, m.Registry())
	defer d.Close()
	c := lifecycle.New(l)
	c.WithWorkers(d.Workers()...)
	c.WithServer(
		server.New(
			constant.Identity,
			&o.Web,
			r,
			func(g *guard.Mux) {
				d.Mount(g)
			},
		).WithMiddleware(m.Traffic, d.Recovery(r)),
	)

	if o.Metric.Address != "" {
		m.Workers(d.Workers())
		c.WithServer(server.New(constant.Identity, &o.Metric, r, m.Mount))
	}

	c.Serve(x)
}
