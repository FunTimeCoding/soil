package dashboard

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/external/grafana_dashboard"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"
)

func (s *Service) save(
	x context.Context,
	d *dashboard.Dashboard,
	sources map[string]*request.Datasource,
	folder string,
) error {
	m, e := grafana_dashboard.Expand(d, sources)

	if e != nil {
		return e
	}

	if f := s.guard.Attempt(
		x,
		func(y context.Context) error {
			return s.client.SaveDashboard(y, m, folder)
		},
	); f != nil {
		return fmt.Errorf("save dashboard %s: %w", d.Identifier, f)
	}
	s.logger.Structured(
		"dashboard_saved",
		constant.IdentifierAttribute,
		d.Identifier,
	)

	if !d.Home || !s.settings.Owned {
		return nil
	}

	if g := s.guard.Attempt(
		x,
		func(y context.Context) error {
			return s.client.SetHomeDashboard(y, d.Identifier)
		},
	); g != nil {
		return fmt.Errorf("set home dashboard %s: %w", d.Identifier, g)
	}

	return nil
}
