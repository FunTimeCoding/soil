package metric_convert

import "github.com/prometheus/common/model"

func metricMap(m model.Metric) map[string]string {
	result := make(map[string]string, len(m))

	for k, v := range m {
		result[string(k)] = string(v)
	}

	return result
}
