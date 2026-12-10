package metric

import (
	"cmp"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"maps"
	"slices"
)

func sortTargets(targets map[string]*target.Target) []*target.Target {
	result := slices.SortedFunc(
		maps.Values(targets),
		func(a *target.Target, b *target.Target) int {
			return cmp.Or(
				cmp.Compare(a.Job, b.Job),
				cmp.Compare(a.Namespace, b.Namespace),
			)
		},
	)

	for _, t := range result {
		slices.SortFunc(
			t.Metrics,
			func(a *metric.Metric, b *metric.Metric) int {
				return cmp.Compare(a.Name, b.Name)
			},
		)
	}

	return result
}
