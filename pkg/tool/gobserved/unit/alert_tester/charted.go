package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/comparison"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_chart"
	"github.com/prometheus/common/model"
	"time"
)

func Charted(
	query string,
	value float64,
) *alert_chart.Chart {
	result := alert_chart.New(
		comparison.Read(query)[0],
		ChartNow().Add(-time.Hour),
		ChartNow(),
	)
	result.Left = []*model.SampleStream{
		Stream(
			map[string]string{"instance": "charlie"},
			ChartNow().Add(-time.Minute),
			value,
		),
	}

	return result
}
