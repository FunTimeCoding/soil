package gomattermostd

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/option"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func Run(
	x context.Context,
	o *option.Mattermost,
	s face.Instrument,
) {
	r := s.Reporter()
	t := s.Recorder()
	l := s.Logger()
	m := metric.New()
	d := daemon.New(x, o, l, r, t)
	defer d.Close()
	m.Workers(d.Workers())
	errors.Panic(d.Wait(x))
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
		).WithMiddleware(m.Traffic, web.RecoveryMiddleware(r)),
	).WithServer(
		server.New(constant.Identity, &o.Metric, r, m.Mount),
	).Serve(x)
}
