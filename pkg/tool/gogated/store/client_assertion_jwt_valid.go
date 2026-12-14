package store

import "context"

func (s *Store) ClientAssertionJWTValid(
	_ context.Context,
	_ string,
	_ string,
) error {
	return nil
}
