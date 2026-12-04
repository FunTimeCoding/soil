package service

func (s *Service) DeleteOtherAuthenticationSessions(identifier string) error {
	if e := s.store.RevokeOtherSessionsRefreshTokens(identifier); e != nil {
		return e
	}

	return s.store.DeleteOtherAuthenticationSessions(identifier)
}
