package daemon

import (
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/route"
)

func (d *Daemon) Mount(g *guard.Mux) {
	d.server.Mount(g)
	g.Token(route.Get(constant.StreamPath), d.claims)
}
