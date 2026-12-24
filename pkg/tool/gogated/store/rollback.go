package store

import "context"

func (s *Store) Rollback(x context.Context) error {
	t := transaction(x)

	if t == nil {
		return nil
	}

	return t.Rollback().Error
}
