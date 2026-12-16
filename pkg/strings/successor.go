package strings

import "slices"

func Successor(
	v []string,
	search string,
) string {
	var result string

	if p := slices.Index(v, search); p != -1 {
		result = v[p+1]
	}

	return result
}
