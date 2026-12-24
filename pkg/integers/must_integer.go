package integers

import "math"

func MustInteger(i uint64) int {
	if i > math.MaxInt {
		panic("out of int range")
	}

	return int(i)
}
