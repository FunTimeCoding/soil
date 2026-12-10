package thresholds

import (
	"cmp"
	"maps"
	"slices"
)

func (t Thresholds) Colors() []string {
	return slices.SortedFunc(
		maps.Keys(t),
		func(a string, b string) int {
			return cmp.Or(cmp.Compare(t[a], t[b]), cmp.Compare(a, b))
		},
	)
}
