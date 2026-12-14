package godirectoryd

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/option"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func Run(
	o *option.Directory,
	i face.Instrument,
) {
	r := i.Reporter()
	t := i.Recorder()
	l := i.Logger()
	m := metric.New()
	d := daemon.New(o, l, r, t)
	defer d.Close()
	m.Peers(d.Workers())
	errors.PanicOnError(d.Wait(context.Background()))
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
		).WithMiddleware(d.Recovery(r)),
	).WithServer(
		server.New(constant.Identity, &o.Metric, r, m.Mount),
	).RunUntilSignal()
}
