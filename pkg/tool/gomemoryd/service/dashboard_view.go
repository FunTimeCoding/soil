package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/dashboard_view"
)

func (s *Service) DashboardView(x context.Context) (*dashboard_view.View, error) {
	result := dashboard_view.New()

	if e := s.countMemories(x, result); e != nil {
		return nil, e
	}

	relations, e := s.VisibleRelations(x)

	if e != nil {
		return nil, e
	}

	result.Relations = len(relations)

	for _, v := range relations {
		if v.Type == "" {
			result.Untyped++
		}
	}

	now := s.clock()
	result.Versions, e = s.RecentVersions(
		x,
		windowStart(now, constant.DashboardVersionWindow),
		constant.DashboardVersionLimit,
	)

	if e != nil {
		return nil, e
	}

	result.Impressions, e = s.store.RecentImpressions(
		x,
		windowStart(now, constant.DashboardImpressionWindow),
	)

	if e != nil {
		return nil, e
	}

	return result, nil
}
