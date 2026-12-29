package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_collector"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
	"github.com/funtimecoding/soil/pkg/service_concern/constant"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
	"time"
)

func TestCollectorCountsEachKindAndLeavesUncheckedOut(t *testing.T) {
	r := concern_report.New()
	r.Add(concern.New("alfa", "one", "", time.Time{}, ""))
	r.Add(concern.New("alfa", "two", "", time.Time{}, ""))
	r.Add(concern.New("charlie", "kept", "", time.Time{}, ""))
	r.Uncheck("charlie", "away")
	y := prometheus.NewRegistry()
	y.MustRegister(
		concern_collector.New(
			func() *concern_report.Report { return r },
			"alfa",
			"bravo",
			"charlie",
		),
	)
	sample := func(
		name string,
		kind string,
	) float64 {
		return metric_tester.New(t).Sample(
			y,
			name,
			map[string]string{constant.KindLabel: kind},
		)
	}
	assert.Float(t, 2, sample(constant.Metric, "alfa"))
	assert.Float(t, 0, sample(constant.Metric, "bravo"))
	assert.Float(t, -1, sample(constant.Metric, "charlie"))
	assert.Float(t, 1, sample(constant.UncheckedMetric, "charlie"))
	assert.Float(t, -1, sample(constant.UncheckedMetric, "alfa"))
}
