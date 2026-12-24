package store

import (
	"context"
	"example/pkg/query"
)

type Store struct {
	database *query.DB
}

func (s *Store) Events(x context.Context) int {
	return s.database.Count()
}

func (s *Store) Total() int {
	return s.database.Count()
}
