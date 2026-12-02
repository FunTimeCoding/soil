package compare_report

import (
	"github.com/funtimecoding/soil/pkg/salt/types/analysis"
	"slices"
)

func allStates(a *analysis.Analysis) []string {
	return slices.Sorted(
		slices.Values(slices.Concat(a.Reached, a.Possible, a.Unreached)),
	)
}
