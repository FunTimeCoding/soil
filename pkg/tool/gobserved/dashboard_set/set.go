package dashboard_set

import "github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard"

type Set struct {
	services map[string]*dashboard.Service
	names    []string
}
