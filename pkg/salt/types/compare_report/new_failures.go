package compare_report

import (
	"github.com/funtimecoding/soil/pkg/salt/types/render_failure"
	"slices"
)

func newFailures(
	earlier []*render_failure.Failure,
	later []*render_failure.Failure,
) []*render_failure.Failure {
	known := map[string][]string{}

	for _, f := range earlier {
		known[f.State] = f.Minions
	}

	result := []*render_failure.Failure{}

	for _, f := range later {
		var minions []string

		for _, m := range f.Minions {
			if !slices.Contains(known[f.State], m) {
				minions = append(minions, m)
			}
		}

		if len(minions) > 0 {
			result = append(result, render_failure.New(f.State, minions))
		}
	}

	return result
}
