package base

import (
	"github.com/funtimecoding/soil/pkg/grafana/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"path/filepath"
)

func (s *Server) Daemon() *daemon.Daemon {
	s.t.Helper()

	if s.daemon == nil {
		o := option.New()
		o.Inventory = s.Inventory()
		o.Dashboards[constant.FixtureInstance] = s.Dashboards()
		o.Grafana = func(*instance.Instance) face.GrafanaClient { return s.Client }
		o.Prometheus = s.prometheus
		o.Alertmanager = s.alertmanager
		o.Loki = s.loki
		o.LitePath = filepath.Join(s.t.TempDir(), "observe.db")

		if s.Metric != nil {
			o.Clock = s.Metric.Clock
		}

		s.daemon = daemon.New(o, logger.New(s.t.Context()), s.Reporter)
		s.t.Cleanup(s.daemon.Close)
	}

	return s.daemon
}
