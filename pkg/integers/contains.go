package integers

import "slices"

func Contains(
	v []int,
	e int,
) bool {
	return slices.Contains(v, e)
}
