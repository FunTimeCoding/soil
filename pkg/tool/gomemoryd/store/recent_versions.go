package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) RecentVersions(
	x context.Context,
	since string,
	limit int,
	excludeTag string,
) ([]memory_record.Version, error) {
	parts := []string{
		`SELECT identifier, memory_identifier, name, content, description, change_time, change_type, source
		FROM memory_version WHERE change_time > ?`,
	}
	arguments := []any{since}

	if excludeTag != "" {
		parts = append(
			parts,
			`AND memory_identifier NOT IN (SELECT memory_identifier FROM memory_tag WHERE tag = ?)`,
		)
		arguments = append(arguments, excludeTag)
	}

	parts = append(parts, `ORDER BY identifier DESC LIMIT ?`)
	arguments = append(arguments, limit)
	rows, e := s.database.QueryContext(x, join.Space(parts...), arguments...)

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
