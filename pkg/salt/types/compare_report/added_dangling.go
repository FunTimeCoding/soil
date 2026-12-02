package compare_report

import (
	"github.com/funtimecoding/soil/pkg/salt/types/dangling"
	"slices"
)

func addedDangling(
	earlier []*dangling.Dangling,
	later []*dangling.Dangling,
) []*dangling.Dangling {
	result := []*dangling.Dangling{}

	for _, d := range later {
		if !slices.ContainsFunc(
			earlier,
			func(e *dangling.Dangling) bool { return *e == *d },
		) {
			result = append(result, d)
		}
	}

	return result
}
