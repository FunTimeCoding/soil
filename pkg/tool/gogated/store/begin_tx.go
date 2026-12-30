package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational/manual_transaction"
)

func (s *Store) BeginTX(x context.Context) (context.Context, error) {
	t, e := manual_transaction.New(s.mapper.WithContext(x))

	if e != nil {
		return x, e
	}

	return context.WithValue(x, transactionKey{}, t), nil
}
