package service

import (
	"context"
	"time"
)

func (s *Service) CreateAuthenticationSession(
	x context.Context,
	userIdentifier string,
	userAgent string,
	address string,
	authenticationTime time.Time,
) (string, error) {
	return s.store.CreateAuthenticationSession(
		x,
		userIdentifier,
		userAgent,
		address,
		authenticationTime,
	)
}
