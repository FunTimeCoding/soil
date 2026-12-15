package reader

import "github.com/funtimecoding/soil/pkg/prometheus/constant"

func Identifiers(given []int) []uint {
	var result []uint

	for _, i := range given {
		if i > 0 && len(result) < constant.HistoryPageMaximum {
			result = append(result, uint(i))
		}
	}

	return result
}
