package pair

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"

func New(
	identifier string,
	git *dashboard.Dashboard,
	grafana map[string]any,
) *Pair {
	return &Pair{Identifier: identifier, Git: git, Grafana: grafana}
}
