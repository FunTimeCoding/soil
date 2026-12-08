package layer

import "slices"

func (l *Layer) touchedChanges(
	touched []string,
	changed []string,
) []string {
	var result []string

	for _, path := range touched {
		if l.contentGuarded(path) {
			continue
		}

		if _, found := slices.BinarySearch(changed, path); found {
			result = append(result, path)
		}
	}

	return result
}
