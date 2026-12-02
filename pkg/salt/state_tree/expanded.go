package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func (t *Tree) expanded(names []string) (map[string]bool, []string) {
	result := map[string]bool{}
	unknown := []string{}

	for _, n := range names {
		area, isArea := strings.CutSuffix(n, constant.AreaSuffix)
		below := join.Empty(area, constant.StateSeparator)
		found := false

		for s := range t.states {
			if s == area || isArea && strings.HasPrefix(s, below) {
				result[s] = true
				found = true
			}
		}

		if !found {
			unknown = append(unknown, n)
		}
	}

	return result, unknown
}
