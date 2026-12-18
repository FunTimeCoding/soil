package peer

func (g *Guard) Claim() {
	g.outages.Claim()
}
