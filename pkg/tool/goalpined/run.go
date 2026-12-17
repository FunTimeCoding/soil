package goalpined

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/option"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func Run(
	x context.Context,
	o *option.Alpine,
	i face.Instrument,
) {
	r := i.Reporter()
	t := i.Recorder()
	l := i.Logger()
	d := daemon.New(o, l, r, t)
	defer d.Close()
	lifecycle.New(l).WithServer(
		server.New(
			constant.Identity,
			&o.Web,
			r,
			func(g *guard.Mux) {
				d.Mount(g)
			},
		).WithMiddleware(web.RecoveryMiddleware(r)),
	).WithServer(
		server.New(constant.Identity, &o.Files, r, d.MountFiles),
	).Serve(x)
}
