package store

import "context"

func (s *Store) Commit(x context.Context) error {
	t := transaction(x)

	if t == nil {
		return nil
	}

	return t.Commit().Error
}
