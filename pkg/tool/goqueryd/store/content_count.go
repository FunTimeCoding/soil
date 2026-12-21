package store

import "github.com/funtimecoding/soil/pkg/errors"

func (s *Store) ContentCount() int {
	var count int
	errors.Panic(
		s.database.QueryRow("SELECT COUNT(*) FROM content").Scan(&count),
	)

	return count
}
