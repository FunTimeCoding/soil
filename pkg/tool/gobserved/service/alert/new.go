package alert

import (
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	prometheusFace "github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"time"
)

func New(
	a *pool.Pool[observability_instance.Instance, *observability_instance.Instance, *instance_client.Client[prometheusFace.AlertmanagerClient]],
	p *pool.Pool[observability_instance.Instance, *observability_instance.Instance, *instance_client.Client[prometheusFace.PrometheusClient]],
	clock func() time.Time,
	userDetail face.UserDetail,
	known face.KnownUsers,
) *Service {
	return &Service{
		pool:       a,
		prometheus: p,
		clock:      clock,
		userDetail: userDetail,
		known:      known,
	}
}
