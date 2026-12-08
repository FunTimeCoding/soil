package flow_tester

func (o *Tester) Issuer() string {
	o.t.Helper()

	return o.server.Issuer()
}
