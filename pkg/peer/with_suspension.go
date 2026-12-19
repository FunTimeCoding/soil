package peer

import "github.com/funtimecoding/soil/pkg/face"

func (g *Guard) WithSuspension(d face.Suspension) *Guard {
	g.outages.WithSuspension(d)

	return g
}
