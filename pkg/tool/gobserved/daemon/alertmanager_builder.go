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

func alertmanagerBuilder(
	o *option.Observe,
	l *logger.Logger,
	r face.Reporter,
) func(*observability_instance.Instance) (*instance_client.Client[prometheusFace.AlertmanagerClient], error) {
	return func(i *observability_instance.Instance) (*instance_client.Client[prometheusFace.AlertmanagerClient], error) {
		a, e := o.Alertmanager(i)

		if e != nil {
			return nil, e
		}

		return instance_client.New(
			a,
			peer.New(
				join.Colon(constant.AlertmanagerPeer, i.Name),
				i.Alertmanager.Host,
				a,
				l,
				r,
			),
		), nil
	}
}
