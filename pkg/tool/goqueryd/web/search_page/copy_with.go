package search_page

import "maps"

func copyWith(
	m map[string]string,
	key string,
	value string,
) map[string]string {
	result := map[string]string{}
	maps.Copy(result, m)
	result[key] = value

	return result
}
