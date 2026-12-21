package authentication_tester

func (o *Tester) Authenticate(returnPath string) *Reply {
	o.t.Helper()

	return o.complete(o.Start(returnPath))
}
