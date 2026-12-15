package reader

import "github.com/funtimecoding/soil/pkg/prometheus/constant"

func Count(n *int) int {
	if n == nil {
		return constant.HistoryTopDefault
	}

	return *n
}
