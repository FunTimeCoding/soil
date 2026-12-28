package goprocessd

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/system/unix_socket"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/domain/control_socket"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/option"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func Run(
	x context.Context,
	o *option.Option,
	i face.Instrument,
) {
	r := i.Reporter()
	t := i.Recorder()
	l := i.Logger()
	d := daemon.New(o, l, r, t)
	defer d.Close()
	w := d.Workers()
	m := metric.New()
	c := lifecycle.New(l)
	c.WithWorkers(w...)
	c.WithServer(
		server.New(
			constant.Identity,
			&o.Web,
			r,
			func(g *guard.Mux) {
				d.Mount(g)
			},
		).WithMiddleware(m.Traffic, web.RecoveryMiddleware(r)).
			WithDefaultCertificate(),
	).WithServer(
		server.New(
			constant.Identity,
			&o.Local,
			r,
			func(g *guard.Mux) { d.MountLocal(g) },
		).WithListener(
			unix_socket.Listen(control_socket.Path(o.Home, o.ProcfilePath)),
		).
			WithMiddleware(m.Traffic, web.RecoveryMiddleware(r)),
	)

	if o.Metric.Address != "" {
		m.Workers(w)
		c.WithServer(server.New(constant.Identity, &o.Metric, r, m.Mount))
	}

	c.Run(x)
	AwaitStop(x, d.Done())
	c.Close()
}
