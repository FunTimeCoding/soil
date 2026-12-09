package service

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/expansion"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"
)

func (s *Service) save(
	x context.Context,
	d *dashboard.Dashboard,
	sources map[string]*request.Datasource,
) error {
	m, e := expansion.New(d, sources)

	if e != nil {
		return e
	}

	if f := s.guard.Attempt(
		x,
		func(y context.Context) error { return s.client.SaveDashboard(y, m) },
	); f != nil {
		return fmt.Errorf("save dashboard %s: %w", d.Identifier, f)
	}

	s.logger.Structured(
		"dashboard_saved",
		constant.IdentifierAttribute,
		d.Identifier,
	)

	if !d.Home {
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
