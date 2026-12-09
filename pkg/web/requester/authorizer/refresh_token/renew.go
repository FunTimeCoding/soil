package refresh_token

func (a *Authorizer) Renew() error {
	_, e := a.current(true)

	return e
}
