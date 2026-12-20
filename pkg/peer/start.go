package peer

import "context"

func (g *Guard) Start(x context.Context) {
	go g.loop(g.scope.Open(x))
}
