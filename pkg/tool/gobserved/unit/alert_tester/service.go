package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func (o *Tester) Service() *alert.Service {
	o.t.Helper()

	if o.service != nil {
		return o.service
	}

	o.service, o.metric = pooled(
		o.t,
		o.Inventory(),
		func(i *observability_instance.Instance) face.AlertmanagerClient {
			return o.Instance(i.Name).Alertmanager
		},
		func(i *observability_instance.Instance) face.PrometheusClient {
			return o.Instance(i.Name).Prometheus
		},
		o.Reporter,
		o.clock,
		o.userDetail,
		o.known,
	)

	return o.service
}
