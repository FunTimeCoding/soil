package grant

func (g *Grant) Holds() bool {
	g.load()

	return g.granted
}
