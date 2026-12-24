package store

import (
	"context"
	"time"
)

func (s *Store) SetClientAssertionJWT(
	x context.Context,
	_ string,
	_ string,
	_ time.Time,
) error {
	return nil
}
