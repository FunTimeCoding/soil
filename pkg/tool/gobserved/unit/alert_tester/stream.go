package alert_tester

import (
	"github.com/prometheus/common/model"
	"time"
)

func Stream(
	labels map[string]string,
	at time.Time,
	value float64,
) *model.SampleStream {
	m := model.Metric{}

	for k, v := range labels {
		m[model.LabelName(k)] = model.LabelValue(v)
	}

	return &model.SampleStream{
		Metric: m,
		Values: []model.SamplePair{
			{
				Timestamp: model.TimeFromUnixNano(at.UnixNano()),
				Value:     model.SampleValue(value),
			},
		},
	}
}
