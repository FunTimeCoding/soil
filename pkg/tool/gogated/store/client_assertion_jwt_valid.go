package store

import "context"

func (s *Store) ClientAssertionJWTValid(
	x context.Context,
	_ string,
	_ string,
) error {
	return nil
}
