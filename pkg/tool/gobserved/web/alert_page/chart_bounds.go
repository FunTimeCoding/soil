package alert_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/web/component/chart/series"
)

func chartBounds(all []*series.Series) (float64, float64) {
	var lowest, highest float64

	for _, s := range all {
		for _, v := range s.Value {
			lowest = min(lowest, v)
			highest = max(highest, v)
		}
	}

	if highest <= lowest {
		return lowest, lowest + 1
	}

	return lowest, highest * constant.ChartRangeHeadroom
}
