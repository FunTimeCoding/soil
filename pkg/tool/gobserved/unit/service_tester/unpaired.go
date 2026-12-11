package service_tester

func (o *Tester) Unpaired() *Tester {
	o.t.Helper()
	o.Instance.Prometheus = nil

	return o
}
