package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model_context"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func (d *Daemon) Mount(
	r face.Reporter,
	t face.Recorder,
	g *guard.Mux,
) {
	model_context.New(d.browser, r, t).Mount(g)
	d.web.Mount(g)
}
