package metric_tester

import "github.com/prometheus/common/model"

func Vector(names ...string) model.Vector {
	var result model.Vector

	for _, n := range names {
		result = append(
			result,
			&model.Sample{
				Metric: model.Metric{model.MetricNameLabel: model.LabelValue(n)},
			},
		)
	}

	return result
}
