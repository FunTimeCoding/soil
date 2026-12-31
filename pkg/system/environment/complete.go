package environment

import "slices"

func Complete(names ...string) bool {
	if !slices.ContainsFunc(names, Exists) {
		return false
	}

	for _, n := range names {
		Required(n)
	}

	return true
}
