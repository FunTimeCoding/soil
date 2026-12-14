package alert_tester

import (
	"github.com/prometheus/common/model"
	"time"
)

func FiringStream(
	labels map[string]string,
	times ...time.Time,
) *model.SampleStream {
	m := model.Metric{"alertstate": "firing"}

	for k, v := range labels {
		m[model.LabelName(k)] = model.LabelValue(v)
	}

	result := &model.SampleStream{Metric: m}

	for _, t := range times {
		result.Values = append(
			result.Values,
			model.SamplePair{
				Timestamp: model.TimeFromUnixNano(t.UnixNano()),
				Value:     1,
			},
		)
	}

	return result
}
