package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/record"
)

func (s *Store) ListSourceTypes(x context.Context) ([]record.SourceTypeTag, error) {
	rows, e := s.database.QueryContext(
		x,
		"SELECT collection, path_prefix, source_type FROM source_type_tag ORDER BY collection, path_prefix",
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []record.SourceTypeTag

	for rows.Next() {
		var t record.SourceTypeTag

		if f := rows.Scan(&t.Collection, &t.PathPrefix, &t.SourceType); f != nil {
			return nil, f
		}

		result = append(result, t)
	}

	return result, nil
}
