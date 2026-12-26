package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/log"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func (o *Tester) Log() *log.Service {
	o.t.Helper()

	if o.log != nil {
		return o.log
	}

	l := logger.New(o.t.Context())
	k := pool.New(
		o.Inventory(),
		func(i *observability_instance.Instance) (*instance_client.Client[face.LokiClient], error) {
			c := o.Instance(i.Name).Loki

			return instance_client.New[face.LokiClient](
				c,
				peer.New(
					join.Colon(constant.LokiPeer, i.Name),
					i.Loki.Host,
					c,
					l,
					o.Reporter,
				),
			), nil
		},
	)
	o.t.Cleanup(k.Close)
	o.log = log.New(k, o.clock)

	return o.log
}
