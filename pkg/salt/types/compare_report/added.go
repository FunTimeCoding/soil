package compare_report

import "slices"

func added(
	earlier []string,
	later []string,
) []string {
	result := []string{}

	for _, s := range later {
		if !slices.Contains(earlier, s) {
			result = append(result, s)
		}
	}

	return result
}
