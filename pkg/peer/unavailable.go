package peer

import "github.com/funtimecoding/soil/pkg/errors/unavailable"

func (g *Guard) Unavailable() error {
	down, h := g.outages.Unreachable(g.name)

	if !down {
		return nil
	}

	return unavailable.New(g.name, h.StartTime, h.Reason)
}
