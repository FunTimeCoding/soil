package service_tester

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"

func (o *Tester) Dashboards() []*dashboard.Dashboard {
	o.t.Helper()

	if !o.Grafana.Writes() {
		return nil
	}

	return dashboard.Load(o.Grafana.Dashboards)
}
