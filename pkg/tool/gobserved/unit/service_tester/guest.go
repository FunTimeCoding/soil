package service_tester

import "github.com/funtimecoding/soil/pkg/tool/gobserved/constant"

func (o *Tester) Guest() *Tester {
	o.t.Helper()
	o.Grafana.Owned = false
	o.Grafana.Folder = constant.FixtureFolder

	return o
}
