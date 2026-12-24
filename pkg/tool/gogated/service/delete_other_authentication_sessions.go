package service

import "context"

func (s *Service) DeleteOtherAuthenticationSessions(x context.Context, identifier string) error {
	if e := s.store.RevokeOtherSessionsRefreshTokens(x, identifier); e != nil {
		return e
	}

	return s.store.DeleteOtherAuthenticationSessions(x, identifier)
}
