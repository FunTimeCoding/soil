package service

import "context"

func (s *Service) Release(
	x context.Context,
	item string,
	owner string,
) error {
	if e := validateClaim(item, owner); e != nil {
		return e
	}

	return s.store.Release(x, item, owner)
}
