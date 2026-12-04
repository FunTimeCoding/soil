package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/types/parse_failure"
	"maps"
	"slices"
)

func (t *Tree) unparsedStates() []*parse_failure.Failure {
	result := []*parse_failure.Failure{}

	for _, name := range slices.Sorted(maps.Keys(t.unparsed)) {
		result = append(result, parse_failure.New(name, t.unparsed[name]))
	}

	return result
}
