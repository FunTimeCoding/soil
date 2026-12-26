package peer

func (g *Guard) Detached() bool {
	detached, _ := g.outages.Detached(g.name)

	return detached
}
