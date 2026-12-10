package service

import "github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"

func (s *Service) find(identifier string) *dashboard.Dashboard {
	for _, d := range s.dashboards {
		if d.Identifier == identifier {
			return d
		}
	}

	return nil
}
