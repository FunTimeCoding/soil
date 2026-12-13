package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/alertmanager_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	observeFace "github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/mock_usage_source"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/prometheus_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"testing"
	"time"
)

func pooled(
	t *testing.T,
	i *instance.Inventory,
	alertmanager func(*instance.Instance) face.AlertmanagerClient,
	prometheus func(*instance.Instance) face.PrometheusClient,
	r *memory.Memory,
	clock func() time.Time,
	userDetail observeFace.UserDetail,
	known observeFace.KnownUsers,
) (*alert.Service, *metric.Service) {
	t.Helper()
	l := logger.New(t.Context())
	a := pool.New(
		i,
		func(i *instance.Instance) (*alertmanager_peered.Peered, error) {
			c := alertmanager(i)

			return alertmanager_peered.New(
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
		func(i *instance.Instance) (*prometheus_peered.Peered, error) {
			c := prometheus(i)

			return prometheus_peered.New(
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
