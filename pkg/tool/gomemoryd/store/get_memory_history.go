package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) GetMemoryHistory(x context.Context, identifier int64) ([]memory_record.Version, error) {
	rows, e := s.database.QueryContext(
		x,
		`SELECT identifier, memory_identifier, name, content, description, change_time, change_type, source
		FROM memory_version WHERE memory_identifier = ? ORDER BY identifier`,
		identifier,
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
