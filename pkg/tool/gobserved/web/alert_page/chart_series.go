package alert_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_chart"
	"github.com/funtimecoding/soil/pkg/web/component/chart/series"
)

func chartSeries(c *alert_chart.Chart) []*series.Series {
	var result []*series.Series

	for i, s := range c.Left {
		result = append(
			result,
			streamSeries(
				s,
				constant.ChartValueLabel,
				constant.ChartSeriesClasses[i%len(constant.ChartSeriesClasses)],
			),
		)
	}

	if c.Comparison.Constant {
		return append(
			result,
			series.New(
				constant.ChartThresholdLabel,
				constant.ChartThresholdClass,
			).
				Add(c.Start, c.Comparison.Number).
				Add(c.End, c.Comparison.Number),
		)
	}

	for _, s := range c.Right {
		result = append(
			result,
			streamSeries(
				s,
				constant.ChartThresholdLabel,
				constant.ChartThresholdClass,
			),
		)
	}

	return result
}
