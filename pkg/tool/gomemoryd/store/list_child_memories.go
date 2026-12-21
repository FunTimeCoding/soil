package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) listChildMemories(parentIdentifier int64) ([]memory_record.MemorySummary, error) {
	rows, e := s.database.Query(
		`SELECT identifier, name, description, type, scope, update_time, parent_identifier
		FROM memory
		WHERE parent_identifier = ? AND is_active = 1
		ORDER BY ordinal, update_time DESC`,
		parentIdentifier,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []memory_record.MemorySummary

	for rows.Next() {
		var m memory_record.MemorySummary
		e := rows.Scan(
			&m.Identifier,
			&m.Name,
			&m.Description,
			&m.Type,
			&m.Scope,
			&m.UpdateTime,
			&m.ParentIdentifier,
		)

		if e != nil {
			return nil, e
		}

		m.Tags = s.memoryTags(m.Identifier)
		result = append(result, m)
	}

	return result, nil
}
