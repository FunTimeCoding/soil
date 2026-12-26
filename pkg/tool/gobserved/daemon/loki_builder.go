package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	prometheusFace "github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func lokiBuilder(
	o *option.Observe,
	l *logger.Logger,
	r face.Reporter,
) func(*observability_instance.Instance) (*instance_client.Client[prometheusFace.LokiClient], error) {
	return func(i *observability_instance.Instance) (*instance_client.Client[prometheusFace.LokiClient], error) {
		c, e := o.Loki(i)

		if e != nil {
			return nil, e
		}

		return instance_client.New(
			c,
			peer.New(
				join.Colon(constant.LokiPeer, i.Name),
				i.Loki.Host,
				c,
				l,
				r,
			),
		), nil
	}
}
