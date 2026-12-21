package peer

import "github.com/funtimecoding/soil/pkg/face"

func (g *Guard) Address() string {
	if g.address != "" {
		return g.address
	}

	if a, okay := g.probe.(face.PeerAddress); okay {
		return a.Address()
	}

	return ""
}
