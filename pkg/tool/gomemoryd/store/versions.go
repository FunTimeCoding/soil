package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) Versions(
	x context.Context,
	since string,
	limit int,
	offset int,
) ([]memory_record.Version, error) {
	rows, e := s.database.QueryContext(
		x,
		`SELECT identifier, memory_identifier, name, content, description, change_time, change_type, source
		FROM memory_version WHERE change_time > ? ORDER BY identifier LIMIT ? OFFSET ?`,
		since,
		limit,
		offset,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var versions []memory_record.Version

	for rows.Next() {
		var v memory_record.Version
		e := rows.Scan(
			&v.Identifier,
			&v.MemoryIdentifier,
			&v.Name,
			&v.Content,
			&v.Description,
			&v.ChangeTime,
			&v.ChangeType,
			&v.Source,
		)

		if e != nil {
			return nil, e
		}

		versions = append(versions, v)
	}

	return versions, nil
}
