package overview

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/prometheus/common/model"
)

func episodeLabels(m model.Metric) map[string]string {
	result := map[string]string{}

	for k, v := range m {
		if k == model.MetricNameLabel || k == prometheusConstant.AlertStateLabel {
			continue
		}

		result[string(k)] = string(v)
	}

	return result
}
