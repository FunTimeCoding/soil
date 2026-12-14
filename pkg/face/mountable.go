package face

import "github.com/funtimecoding/soil/pkg/web/guard"

type Mountable interface {
	Mount(g *guard.Mux)
}
