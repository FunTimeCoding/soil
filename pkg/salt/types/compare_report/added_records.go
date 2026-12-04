package compare_report

import "slices"

func addedRecords[T comparable](
	earlier []*T,
	later []*T,
) []*T {
	result := []*T{}

	for _, d := range later {
		if !slices.ContainsFunc(earlier, func(e *T) bool { return *e == *d }) {
			result = append(result, d)
		}
	}

	return result
}
