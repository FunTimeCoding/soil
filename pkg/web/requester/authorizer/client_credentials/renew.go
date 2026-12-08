package client_credentials

func (a *Authorizer) Renew() error {
	a.mutex.Lock()
	a.source = nil
	a.mutex.Unlock()
	s, e := a.ensureSource()

	if e != nil {
		return e
	}

	_, f := s.Token()

	return f
}
