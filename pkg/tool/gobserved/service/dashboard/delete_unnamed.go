package dashboard

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"slices"
)

func (s *Service) deleteUnnamed(
	x context.Context,
	named map[string]bool,
) []error {
	live, e := peer.Guarded(x, s.guard, s.client.Dashboards)

	if e != nil {
		return []error{fmt.Errorf("list dashboards: %w", e)}
	}

	var result []error

	for _, d := range live {
		if named[d.Identifier] {
			continue
		}

		if !s.settings.Owned && !slices.Contains(d.Tags, constant.DashboardTag) {
			continue
		}

		if f := s.guard.Attempt(
			x,
			func(y context.Context) error {
				return s.client.DeleteDashboard(y, d.Identifier)
			},
		); f != nil {
			result = append(
				result,
				fmt.Errorf("delete dashboard %s: %w", d.Identifier, f),
			)

			continue
		}
		s.logger.Structured(
			"dashboard_deleted",
			constant.IdentifierAttribute,
			d.Identifier,
			constant.TitleAttribute,
			d.Title,
		)
	}

	return result
}
