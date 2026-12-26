package peer

import (
	"context"
	"time"
)

func (g *Guard) restore(y context.Context) {
	delay := g.minimum

	for g.Unavailable() != nil {
		select {
		case <-y.Done():
			return
		case <-time.After(delay):
		}

		e := g.probe.Reachable(y)

		if y.Err() != nil {
			return
		}

		g.handle(g.outages.Attribute(g.name, e))
		delay = min(2*delay, g.maximum)
	}
}
