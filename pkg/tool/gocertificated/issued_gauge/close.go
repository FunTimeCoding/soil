package issued_gauge

func (g *Gauge) Close() {
	g.clock.Close()
}
