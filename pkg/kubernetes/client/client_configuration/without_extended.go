package client_configuration

import (
	"slices"
	"strings"
)

func WithoutExtended(names []string) []string {
	var result []string

	for _, e := range names {
		if slices.Contains(result, e) {
			continue
		}

		var isExtendedName bool

		for _, inner := range names {
			if e == inner {
				continue
			}

			if strings.HasPrefix(e, inner) {
				isExtendedName = true
			}
		}

		if isExtendedName {
			continue
		}

		result = append(result, e)
	}

	return result
}
