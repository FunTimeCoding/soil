package base

import (
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/grafana/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/option"
)

func (s *Server) Daemon() *daemon.Daemon {
	s.t.Helper()

	if s.daemon == nil {
		o := option.New()
		o.Dashboards = catalog.Load(fixture.Path(systemConstant.GrafanaPath))
		o.Client = func() face.GrafanaClient { return s.Client }
		s.daemon = daemon.New(o, logger.New(s.t.Context()), s.Reporter)
		s.t.Cleanup(s.daemon.Close)
	}

	return s.daemon
}
