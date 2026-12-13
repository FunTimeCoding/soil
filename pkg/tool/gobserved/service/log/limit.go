package log

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
)

func Limit(requested int) int {
	if requested <= 0 {
		return constant.LogDefaultLimit
	}

	return min(requested, prometheusConstant.LokiMaximumLimit)
}
