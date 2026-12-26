package metric_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func (o *Tester) Service() *metric.Service {
	o.t.Helper()

	if o.service != nil {
		return o.service
	}

	l := logger.New(o.t.Context())
	p := pool.New(
		o.Inventory(),
		func(i *observability_instance.Instance) (*instance_client.Client[face.PrometheusClient], error) {
			c := o.instances[i.Name]

			return instance_client.New[face.PrometheusClient](
				c,
				peer.New(
					join.Colon(constant.InstancePeer, i.Name),
					i.Prometheus.Host,
					c,
					l,
					o.Reporter,
				),
			), nil
		},
	)
	o.t.Cleanup(p.Close)
	o.service = metric.New(p, o.Inventory(), o.Source, o.Clock)

	return o.service
}
