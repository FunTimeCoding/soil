package peer

func (g *Guard) WithApplication() *Guard {
	g.outages.WithApplication()

	return g
}
