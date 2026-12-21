package store

import "github.com/funtimecoding/soil/pkg/errors"

func (s *Store) activeDocumentPaths(collection string) []string {
	rows, e := s.database.Query(
		"SELECT path FROM document WHERE collection = ?",
		collection,
	)
	errors.Panic(e)
	defer errors.PanicClose(rows)
	var result []string

	for rows.Next() {
		var path string
		errors.Panic(rows.Scan(&path))
		result = append(result, path)
	}

	errors.Panic(rows.Err())

	return result
}
