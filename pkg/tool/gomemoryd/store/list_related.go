package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) ListRelated(x context.Context, identifier int64) ([]memory_record.Related, error) {
	rows, e := s.database.QueryContext(
		x,
		`SELECT m.identifier, m.name, m.description, m.scope, r.type
		FROM memory_relation r
		JOIN memory m ON m.identifier = CASE
			WHEN r.source_identifier = ? THEN r.target_identifier
			ELSE r.source_identifier
		END
		WHERE (r.source_identifier = ? OR r.target_identifier = ?)
		AND m.is_active = 1
		ORDER BY r.create_time`,
		identifier,
		identifier,
		identifier,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []memory_record.Related

	for rows.Next() {
		var r memory_record.Related
		f := rows.Scan(
			&r.Identifier,
			&r.Name,
			&r.Description,
			&r.Scope,
			&r.Type,
		)

		if f != nil {
			return nil, f
		}

		result = append(result, r)
	}

	for i := range result {
		result[i].Tags = s.memoryTags(x, result[i].Identifier)
	}

	return result, nil
}
