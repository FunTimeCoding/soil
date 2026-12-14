package daemon

import "github.com/funtimecoding/soil/pkg/web/guard"

func (d *Daemon) Mount(g *guard.Mux) {
	d.server.Mount(g)
	d.modelContext.Mount(g)

	if g.HasSession() {
		g.SignedIn(d.known.Record)
	}

	d.web.Mount(g)
}
