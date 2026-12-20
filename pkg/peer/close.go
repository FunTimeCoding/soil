package peer

func (g *Guard) Close() {
	g.scope.Cancel()
}
