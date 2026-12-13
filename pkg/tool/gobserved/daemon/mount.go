package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context"
	gobserved "github.com/funtimecoding/soil/pkg/tool/gobserved/server"
	"github.com/funtimecoding/soil/pkg/web"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
)

func (d *Daemon) Mount(
	r face.Reporter,
	t face.Recorder,
	g *guard.Mux,
) {
	g.TokenMount(
		webConstant.InterfacePath,
		server.HandlerFromMux(
			server.NewStrictHandler(
				gobserved.New(
					d.dashboards,
					d.metric,
					d.alert,
					d.log,
					d.inventory,
					r,
				),
				[]server.StrictMiddlewareFunc{
					web.RecordingMiddleware[server.StrictHandlerFunc](t),
				},
			),
			http.NewServeMux(),
		),
	)
	model_context.New(
		d.metric,
		d.alert,
		d.log,
		d.dashboards,
		d.inventory,
		d.selection,
		r,
		t,
	).Mount(g)

	if g.HasSession() {
		g.SignedIn(d.known.Record)
	}

	d.web.Mount(g)
}
