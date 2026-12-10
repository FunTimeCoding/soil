package dashboard_set

import "github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard"

func (s *Set) Add(
	instance string,
	v *dashboard.Service,
) {
	s.services[instance] = v
	s.names = append(s.names, instance)
}
