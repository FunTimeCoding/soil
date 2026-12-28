package peer

import "time"

func (g *Guard) ObserveCalls(observe func(time.Duration)) {
	g.observe.Store(&observe)
}
