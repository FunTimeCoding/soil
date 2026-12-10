package metric

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func indexScraped(scraped []v1.MetricMetadata) map[string]v1.MetricMetadata {
	result := make(map[string]v1.MetricMetadata)

	for _, m := range scraped {
		result[metadataKey(
			m.Target[string(prometheusConstant.JobLabel)],
			m.Target[prometheusConstant.NamespaceLabel],
			m.Metric,
		)] = m
	}

	return result
}
