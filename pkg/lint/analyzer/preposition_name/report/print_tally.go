package report

import (
	"github.com/funtimecoding/soil/pkg/console"
	"maps"
	"slices"
	"sort"
)

func printTally(
	title string,
	counts map[string]int,
	limit int,
) {
	keys := slices.Collect(maps.Keys(counts))
	sort.Slice(
		keys,
		func(
			i int,
			j int,
		) bool {
			if counts[keys[i]] != counts[keys[j]] {
				return counts[keys[i]] > counts[keys[j]]
			}

			return keys[i] < keys[j]
		},
	)
	console.Format("\n%s\n", title)

	for i, k := range keys {
		if limit > 0 && i == limit {
			console.Format("  ... %d more\n", len(keys)-limit)

			return
		}

		console.Format("%5d  %s\n", counts[k], k)
	}
}
