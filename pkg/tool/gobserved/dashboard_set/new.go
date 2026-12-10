package dashboard_set

import "github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard"

func New() *Set {
	return &Set{services: make(map[string]*dashboard.Service)}
}
