package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/render_coverage"
	"github.com/funtimecoding/soil/pkg/salt/types/silent_edge"
)

func (t *Tree) silentSteps(
	states []string,
	c *render_coverage.Coverage,
) []*silent_edge.Edge {
	var result []*silent_edge.Edge

	for i := 0; i+1 < len(states); i++ {
		owner, next := states[i], states[i+1]
		var step []*silent_edge.Edge
		fires := false

		for _, l := range t.links[owner] {
			if l.Target != next {
				continue
			}

			if len(l.Edge.Guards) == 0 || c.Firing[l.Edge] {
				fires = true

				break
			}

			step = append(
				step,
				silent_edge.New(
					owner,
					constant.EdgeKindNames[l.Edge.Kind],
					l.Edge.Target,
					l.Edge.Line,
					c.Rendered[owner],
				),
			)
		}

		if !fires {
			result = append(result, step...)
		}
	}

	return result
}
