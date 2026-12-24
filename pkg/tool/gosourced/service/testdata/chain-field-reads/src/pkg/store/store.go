package store

import (
	"context"
	"example/pkg/query"
)

type Store struct {
	database *query.DB
}

func New(d *query.DB) *Store {
	return &Store{database: d}
}

func (s *Store) Events(x context.Context) int {
	return s.database.Find(nil).Count()
}

func (s *Store) Save(x context.Context) error {
	return query.Transact(
		s.database,
		func(*query.DB) error {
			return nil
		},
	)
}

func (s *Store) Chained(x context.Context) int {
	return s.database.WithContext(x).Count()
}

func (s *Store) Replace(d *query.DB) {
	s.database = d
}

func count(x context.Context, s *Store) int {
	return s.database.Count()
}
