package alert_page

import "slices"

func labelValues(
	labels map[string]string,
	keys []string,
) []string {
	var result []string

	for _, k := range keys {
		if v := labels[k]; v != "" && !slices.Contains(result, v) {
			result = append(result, v)
		}
	}

	return result
}
