package compare_report

import (
	"github.com/funtimecoding/soil/pkg/salt/types/minion_key"
	"github.com/funtimecoding/soil/pkg/salt/types/render_change"
	"maps"
	"slices"
)

func renderChanges(
	earlier map[minion_key.Key]map[string]bool,
	later map[minion_key.Key]map[string]bool,
) []*render_change.Change {
	minions := map[string][]string{}

	for k, states := range earlier {
		for s := range states {
			if !later[k][s] {
				minions[s] = append(minions[s], k.Identifier)
			}
		}
	}

	result := []*render_change.Change{}

	for _, s := range slices.Sorted(maps.Keys(minions)) {
		slices.Sort(minions[s])
		result = append(result, render_change.New(s, minions[s]))
	}

	return result
}
