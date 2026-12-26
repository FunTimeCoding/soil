package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	observeFace "github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard_set/mock_usage_source"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"testing"
	"time"
)

func pooled(
	t *testing.T,
	i *observability_instance.Inventory,
	alertmanager func(*observability_instance.Instance) face.AlertmanagerClient,
	prometheus func(*observability_instance.Instance) face.PrometheusClient,
	r *memory.Memory,
	clock func() time.Time,
	userDetail observeFace.UserDetail,
	known observeFace.KnownUsers,
) (*alert.Service, *metric.Service) {
	t.Helper()
	l := logger.New(t.Context())
	a := pool.New(
		i,
		func(i *observability_instance.Instance) (*instance_client.Client[face.AlertmanagerClient], error) {
			c := alertmanager(i)

			return instance_client.New[face.AlertmanagerClient](
				c,
				peer.New(
					join.Colon(constant.AlertmanagerPeer, i.Name),
					i.Alertmanager.Host,
					c,
					l,
					r,
				),
			), nil
		},
	)
	t.Cleanup(a.Close)
	p := pool.New(
		i,
		func(i *observability_instance.Instance) (*instance_client.Client[face.PrometheusClient], error) {
			c := prometheus(i)

			return instance_client.New[face.PrometheusClient](
				c,
				peer.New(
					join.Colon(constant.PrometheusPeer, i.Name),
					i.Prometheus.Host,
					c,
					l,
					r,
				),
			), nil
		},
	)
	t.Cleanup(p.Close)

	return alert.New(a, p, clock, userDetail, known),
		metric.New(p, i, mock_usage_source.New(), clock)
}
