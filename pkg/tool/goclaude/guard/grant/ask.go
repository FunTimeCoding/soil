package grant

func (g *Grant) Ask(reason string) {
	g.asks = append(g.asks, reason)
}
