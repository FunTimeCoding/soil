package dashboard_set

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard"
)

func (s *Set) Resolve(explicit string) (*dashboard.Service, error) {
	if explicit == "" && len(s.names) == 0 {
		return nil, not_found.Format("no instance has a grafana")
	}

	name, e := inventory.Resolve(explicit, s.names)

	if e != nil {
		return nil, e
	}

	return s.Service(name)
}
