package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/prometheus_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
)

func prometheusBuilder(
	o *option.Observe,
	l *logger.Logger,
	r face.Reporter,
) func(*instance.Instance) (*prometheus_peered.Peered, error) {
	return func(i *instance.Instance) (*prometheus_peered.Peered, error) {
		c, e := o.Prometheus(i)

		if e != nil {
			return nil, e
		}

		return prometheus_peered.New(
			c,
			peer.New(
				join.Colon(constant.InstancePeer, i.Name),
				i.Prometheus.Host,
				c,
				l,
				r,
			),
		), nil
	}
}
