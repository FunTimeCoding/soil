package daemon

import "github.com/funtimecoding/soil/pkg/web/guard"

func (d *Daemon) Mount(g *guard.Mux) {
	d.server.Mount(g)
	d.webhook.Mount(g)
	d.modelContext.Mount(g)
	d.web.Mount(g)
}
