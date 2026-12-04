package service

func (s *Service) DeleteAuthenticationSession(identifier string) error {
	if e := s.store.RevokeSessionRefreshTokens(identifier); e != nil {
		return e
	}

	return s.store.DeleteAuthenticationSession(identifier)
}
