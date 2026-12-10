package dashboard_tester

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"

func (o *Tester) Dashboards() []*dashboard.Dashboard {
	return o.dashboards
}
