package gofirefoxd

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/option"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func Run(
	x context.Context,
	o *option.Firefox,
	s face.Instrument,
) {
	r := s.Reporter()
	t := s.Recorder()
	l := s.Logger()
	d := daemon.New(o, l, r, t)
	defer d.Close()
	m := metric.New()
	c := lifecycle.New(l)
	c.WithServer(
		server.New(
			constant.Identity,
			&o.Bridge,
			r,
			d.MountBridge,
		).WithMiddleware(m.Traffic, web.RecoveryMiddleware(r)),
	).WithServer(
		server.New(
			constant.Identity,
			&o.Web,
			r,
			func(g *guard.Mux) {
				d.Mount(g)
			},
		).WithMiddleware(m.Traffic, web.RecoveryMiddleware(r)).
			WithDefaultCertificate(),
	)

	if o.Metric.Address != "" {
		c.WithServer(server.New(constant.Identity, &o.Metric, r, m.Mount))
	}

	c.Serve(x)
}
