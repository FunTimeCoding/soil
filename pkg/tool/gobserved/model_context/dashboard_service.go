package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard"
)

func (s *Server) dashboardService(x context.Context) (*dashboard.Service, error) {
	name, e := s.instances.Resolve(x)

	if e != nil {
		return nil, e
	}

	return s.dashboards.Service(name)
}
