package share_bound

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/segment"
)

func bounded(name string) (float64, bool) {
	parts := segment.Segments(name)

	if len(parts) == 0 {
		return 0, false
	}

	bound, found := constant.BoundedQuantityWords[parts[len(parts)-1]]

	return bound, found
}
