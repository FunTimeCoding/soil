package policy_tester

func (o *Tester) AllowsWithConfiguration(
	command string,
	variables ...string,
) bool {
	o.t.Helper()

	return o.walk().WithConfiguration(variables...).Allows(command)
}
