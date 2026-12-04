package flow_tester

func (o *Tester) Port() int {
	o.t.Helper()

	return o.server.Served().Port
}
