package dashboard_set

import (
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard"
)

func (s *Set) Resolve(explicit string) (*dashboard.Service, error) {
	name, e := inventory.Resolve(explicit, s.names)

	if e != nil {
		return nil, e
	}

	return s.For(name)
}
