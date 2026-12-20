package peer

import "context"

func (g *Guard) loop(y context.Context) {
	for {
		select {
		case <-y.Done():
			return
		case <-g.wake:
		}

		g.restore(y)
	}
}
