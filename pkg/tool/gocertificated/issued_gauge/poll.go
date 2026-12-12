package issued_gauge

func (g *Gauge) Poll() {
	g.clock.Poll()
}
