package host_index

import "strings"

func bareAddress(v string) string {
	result, _, _ := strings.Cut(v, "/")

	return result
}
