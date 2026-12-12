package peer

import "maps"

func (g *Guard) Outcomes() map[string]uint64 {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	return maps.Clone(g.outcomes)
}
