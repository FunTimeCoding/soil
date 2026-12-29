package service_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/prometheus/common/model"
)

func (o *Tester) SeedSamples(
	query string,
	metrics ...model.Metric,
) {
	o.t.Helper()
	var result model.Vector

	for _, m := range metrics {
		result = append(result, &model.Sample{Metric: m, Value: 1})
	}

	o.Prometheus.SeedResult(query, query_result.New(result, nil, nil))
}
