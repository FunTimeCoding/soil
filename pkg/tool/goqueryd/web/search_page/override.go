package search_page

import "maps"

func override(
	m map[string]string,
	key string,
	value string,
) map[string]string {
	result := map[string]string{}
	maps.Copy(result, m)
	result[key] = value

	return result
}
