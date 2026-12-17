package policy_tester

func (o *Tester) Blockers(command string) []string {
	o.t.Helper()
	w := o.Policy()
	w.Allows(command)

	return w.Blockers()
}
