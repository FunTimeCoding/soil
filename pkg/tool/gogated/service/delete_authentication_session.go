package service

import "context"

func (s *Service) DeleteAuthenticationSession(x context.Context, identifier string) error {
	if e := s.store.RevokeSessionRefreshTokens(x, identifier); e != nil {
		return e
	}

	return s.store.DeleteAuthenticationSession(x, identifier)
}
