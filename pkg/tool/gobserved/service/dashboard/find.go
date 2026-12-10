package dashboard

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"

func (s *Service) find(identifier string) *dashboard.Dashboard {
	for _, d := range s.dashboards {
		if d.Identifier == identifier {
			return d
		}
	}

	return nil
}
