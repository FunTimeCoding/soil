package goraidparsed

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/option"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func Run(
	x context.Context,
	o *option.Parser,
	s face.Instrument,
) {
	r := s.Reporter()
	t := s.Recorder()
	l := s.Logger()
	d := daemon.New(o, l, r, t)
	m := metric.New()
	c := lifecycle.New(l)
	c.WithServer(
		server.New(
			constant.Identity,
			&o.Web,
			r,
			func(g *guard.Mux) {
				d.Mount(g)
			},
		).WithMiddleware(m.Traffic, web.RecoveryMiddleware(r)),
	)

	if o.Metric.Address != "" {
		c.WithServer(server.New(constant.Identity, &o.Metric, r, m.Mount))
	}

	c.Serve(x)
}
