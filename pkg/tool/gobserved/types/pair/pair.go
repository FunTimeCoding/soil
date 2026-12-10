package pair

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"

type Pair struct {
	Identifier string
	Git        *dashboard.Dashboard
	Grafana    map[string]any
}
