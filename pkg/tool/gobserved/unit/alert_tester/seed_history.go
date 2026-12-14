package alert_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/prometheus/common/model"
	"time"
)

func (o *Tester) SeedHistory(
	step time.Duration,
	streams ...*model.SampleStream,
) {
	o.Alfa().Prometheus.SeedResult(
		fmt.Sprintf(
			`max_over_time(ALERTS{alertname="Bravo", alertstate="firing"}[%s])`,
			model.Duration(step),
		),
		query_result.New(model.Matrix(streams), nil, nil),
	)
}
