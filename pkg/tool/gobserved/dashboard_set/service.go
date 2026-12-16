package dashboard_set

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard"
)

func (s *Set) Service(instance string) (*dashboard.Service, error) {
	result, okay := s.services[instance]

	if !okay {
		return nil, not_found.Format("instance %s has no grafana", instance)
	}

	return result, nil
}
