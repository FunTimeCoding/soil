package store

import "context"

func (s *Store) BeginTX(x context.Context) (context.Context, error) {
	t := s.mapper.WithContext(x).Begin()

	if t.Error != nil {
		return x, t.Error
	}

	return context.WithValue(x, transactionKey{}, t), nil
}
