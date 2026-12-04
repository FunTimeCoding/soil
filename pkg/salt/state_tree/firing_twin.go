package state_tree

import "github.com/funtimecoding/soil/pkg/salt/types/edge"

func (t *Tree) firingTwin(
	state string,
	e *edge.Edge,
	firing map[*edge.Edge]bool,
) bool {
	for _, other := range t.edges[state] {
		if other == e || other.Kind != e.Kind || other.Target != e.Target {
			continue
		}

		if len(other.Guards) == 0 || firing[other] {
			return true
		}
	}

	return false
}
