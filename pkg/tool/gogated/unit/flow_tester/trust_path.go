package flow_tester

func (o *Tester) TrustPath() string {
	o.t.Helper()

	return o.server.Certificate().Path()
}
