package peer

import (
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/peer/constant"
)

func (g *Guard) count(e error) {
	class := constant.OkayOutcome

	if e != nil {
		class = classify.Class(e)

		if class == "" {
			class = constant.UnclassifiedOutcome
		}
	}

	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.outcomes[class]++
}
