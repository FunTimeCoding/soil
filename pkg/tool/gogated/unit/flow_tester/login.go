package flow_tester

func (o *Tester) Login(
	clientIdentifier string,
	redirectLocator string,
	mail string,
	password string,
	source string,
) (int, string) {
	o.t.Helper()

	return o.PostLogin(
		o.OpenLogin(clientIdentifier, redirectLocator),
		mail,
		password,
		source,
	)
}
