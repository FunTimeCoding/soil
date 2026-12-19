package peer

import "github.com/funtimecoding/soil/pkg/peer/call_outcome"

func (g *Guard) count(e error) {
	class := call_outcome.Class(e)
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.outcomes[class]++
}
