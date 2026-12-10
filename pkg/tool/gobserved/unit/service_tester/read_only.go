package service_tester

func (o *Tester) ReadOnly() *Tester {
	o.t.Helper()
	o.Grafana.Owned = false
	o.Grafana.Dashboards = ""

	return o
}
