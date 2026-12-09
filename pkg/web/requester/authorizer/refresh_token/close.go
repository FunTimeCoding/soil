package refresh_token

func (a *Authorizer) Close() {
	a.pool.Close()
}
