package guard

import "strings"

func askReasons(
	reason string,
	grants []string,
) string {
	if reason != "" {
		grants = append([]string{reason}, grants...)
	}

	return strings.Join(grants, "; ")
}
