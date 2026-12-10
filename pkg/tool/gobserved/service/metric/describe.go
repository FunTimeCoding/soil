package metric

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/metric"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func describe(
	m *metric.Metric,
	job string,
	namespace string,
	scraped map[string]v1.MetricMetadata,
	named map[string][]v1.Metadata,
) {
	for _, name := range []string{m.Name, family(m.Name)} {
		if s, okay := scraped[metadataKey(job, namespace, name)]; okay {
			m.Type = string(s.Type)
			m.Help = s.Help

			return
		}

		if n := named[name]; len(n) > 0 {
			m.Type = string(n[0].Type)
			m.Help = n[0].Help

			return
		}
	}
}
