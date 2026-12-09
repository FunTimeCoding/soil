package sign_on_tester

func (o *Tester) SignIn(returnPath string) *Reply {
	o.t.Helper()

	return o.complete(o.Start(returnPath))
}
