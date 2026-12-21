package level_crossing

import "github.com/funtimecoding/soil/pkg/math/numeric"

func FallingReach[T numeric.Number](
	past T,
	now T,
	threshold T,
) bool {
	return past > threshold && now <= threshold
}
