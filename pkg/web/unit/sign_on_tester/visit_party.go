package sign_on_tester

func (o *Tester) VisitParty(path string) *Reply {
	o.t.Helper()

	return o.visit(o.Party.Target(path))
}
