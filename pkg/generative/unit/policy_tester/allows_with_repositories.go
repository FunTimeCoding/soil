package policy_tester

func (o *Tester) AllowsWithRepositories(
	command string,
	repositories ...string,
) bool {
	o.t.Helper()

	return o.walk().WithRepositories(repositories...).Allows(command)
}
