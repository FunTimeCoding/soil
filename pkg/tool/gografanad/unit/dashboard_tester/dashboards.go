package dashboard_tester

import "github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"

func (o *Tester) Dashboards() []*dashboard.Dashboard {
	return o.dashboards
}
