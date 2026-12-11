package metric_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/prometheus_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
)

func (o *Tester) Service() *metric.Service {
	o.t.Helper()

	if o.service != nil {
		return o.service
	}

	l := logger.New(o.t.Context())
	p := pool.New(
		o.Inventory(),
		func(i *instance.Instance) (*prometheus_peered.Peered, error) {
			c := o.instances[i.Name]

			return prometheus_peered.New(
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
