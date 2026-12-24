package store

import "context"

func (s *Store) SetSourceType(
	x context.Context,
	collection string,
	pathPrefix string,
	sourceType string,
) error {
	pathPrefix = normalizePathPrefix(pathPrefix)

	if sourceType == "" {
		_, e := s.database.ExecContext(
			x,
			"DELETE FROM source_type_tag WHERE collection = ? AND path_prefix = ?",
			collection,
			pathPrefix,
		)

		return e
	}

	_, e := s.database.ExecContext(
		x,
		`INSERT INTO source_type_tag (collection, path_prefix, source_type)
		VALUES (?, ?, ?)
		ON CONFLICT(collection, path_prefix) DO UPDATE SET source_type = excluded.source_type`,
		collection,
		pathPrefix,
		sourceType,
	)

	return e
}
