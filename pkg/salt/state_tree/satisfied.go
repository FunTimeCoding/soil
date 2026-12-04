package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/edge"
	"slices"
	"strings"
)

func (t *Tree) satisfied(r *edge.Edge) bool {
	for _, d := range t.declarations {
		if r.Module != "" &&
			r.Module != constant.IdentifierModule &&
			!slices.Contains(d.Modules, r.Module) {
			continue
		}

		for _, candidate := range append([]string{d.Target}, d.Names...) {
			if strings.Contains(candidate, constant.VariableBegin) {
				if dynamicPattern(candidate).MatchString(r.Target) {
					return true
				}

				continue
			}

			if glob(r.Target).MatchString(candidate) {
				return true
			}
		}
	}

	return false
}
