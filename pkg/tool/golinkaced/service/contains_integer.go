package service

import "slices"

func containsInteger(
	s []int,
	v int,
) bool {
	return slices.Contains(s, v)
}
