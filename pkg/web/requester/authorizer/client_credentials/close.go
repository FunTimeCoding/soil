package client_credentials

func (a *Authorizer) Close() {
	a.pool.Close()
}
