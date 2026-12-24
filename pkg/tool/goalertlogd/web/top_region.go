package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/web/dashboard_page"
	"maragu.dev/gomponents"
)

func (s *Server) topRegion(x context.Context) gomponents.Node {
	records, e := s.service.TopAlerts(x, 25, window.Whole())
	errors.Panic(e)

	return dashboard_page.Top(records)
}
