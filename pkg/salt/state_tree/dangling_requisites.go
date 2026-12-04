package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/dangling_requisite"
	"maps"
	"slices"
	"strings"
)

func (t *Tree) danglingRequisites() []*dangling_requisite.Requisite {
	result := []*dangling_requisite.Requisite{}

	for _, name := range slices.Sorted(maps.Keys(t.requisites)) {
		for _, r := range t.requisites[name] {
			if strings.Contains(r.Target, constant.VariableBegin) ||
				t.satisfied(r) {
				continue
			}

			result = append(
				result,
				dangling_requisite.New(
					name,
					r.Owner,
					r.Module,
					r.Target,
					r.Line,
				),
			)
		}
	}

	return result
}
