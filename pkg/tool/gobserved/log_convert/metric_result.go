package log_convert

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/model_context/paginate"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/query_result"
	"time"
)

func MetricResult(
	r *query_result.Result,
	limit int,
	offset int,
) *SlimMetricResult {
	samples := []SlimSample{}

	for _, v := range r.Result {
		if len(v.Value) != 2 {
			continue
		}

		var at string

		if seconds, okay := v.Value[0].(float64); okay {
			at = time.Unix(0, int64(seconds*1e9)).UTC().Format(time.RFC3339)
		}

		samples = append(
			samples,
			SlimSample{
				Labels: v.Metric,
				Value:  fmt.Sprint(v.Value[1]),
				Time:   at,
			},
		)
	}

	return &SlimMetricResult{
		Type:    r.ResultType,
		Samples: paginate.Slice(samples, limit, offset),
		Total:   len(samples),
	}
}
