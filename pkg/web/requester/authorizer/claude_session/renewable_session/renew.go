package renewable_session

func (a *Authorizer) Renew() error {
	return a.inner.Renew()
}
