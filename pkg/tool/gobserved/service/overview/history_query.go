package overview

import (
	"fmt"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/prometheus/common/model"
	"time"
)

func historyQuery(
	name string,
	step time.Duration,
) string {
	return fmt.Sprintf(
		constant.HistoryRangeFormat,
		prometheusConstant.AlertsMetric,
		selector(
			[2]string{prometheusConstant.AlertnameLabel, name},
			[2]string{
				prometheusConstant.AlertStateLabel,
				prometheusConstant.FiringState,
			},
		),
		model.Duration(step),
	)
}
