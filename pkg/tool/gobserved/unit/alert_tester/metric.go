package alert_tester

import "github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"

func (o *Tester) Metric() *metric.Service {
	o.t.Helper()
	o.Service()

	return o.metric
}
