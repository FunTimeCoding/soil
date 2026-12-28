package gosecretd

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/option"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func Run(
	x context.Context,
	o *option.Secret,
	i face.Instrument,
) {
	r := i.Reporter()
	t := i.Recorder()
	l := i.Logger()
	m := metric.New()
	d := daemon.New(o, l, r, t, m.Registry())
	defer d.Close()
	m.Workers(d.Workers())
	c := lifecycle.New(l)
	c.WithWorkers(d.Workers()...)
	c.WithServer(
		server.New(constant.Identity, &o.Metric, r, m.Mount),
	).WithServer(
		server.New(
			constant.Identity,
			&o.Web,
			r,
			func(g *guard.Mux) {
				d.Mount(g)
			},
		).WithMiddleware(m.Traffic, web.RecoveryMiddleware(r)),
	).Serve(x)
}
