package state_tree

import "slices"

func distinct(values []string) []string {
	return slices.Compact(slices.Sorted(slices.Values(values)))
}
