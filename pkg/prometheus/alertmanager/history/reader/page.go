package reader

import "github.com/funtimecoding/soil/pkg/prometheus/constant"

func Page(limit *int) int {
	if limit == nil {
		return constant.HistoryPageDefault
	}

	return min(max(*limit, 1), constant.HistoryPageMaximum)
}
