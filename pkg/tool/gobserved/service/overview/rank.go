package overview

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"slices"
)

func rank(severity string) int {
	if i := slices.Index(prometheusConstant.Severities, severity); i >= 0 {
		return i
	}

	return len(prometheusConstant.Severities)
}
