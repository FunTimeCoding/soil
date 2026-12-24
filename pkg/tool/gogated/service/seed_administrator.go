package service

import "context"

func (s *Service) SeedAdministrator(
	x context.Context,
	mail string,
	password string,
) error {
	return s.store.SeedAdministrator(x, mail, password)
}
