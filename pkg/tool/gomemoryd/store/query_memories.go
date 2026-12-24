package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) queryMemories(
	x context.Context,
	memoryType string,
	tag string,
	scope string,
	activeOnly bool,
	rootsOnly *bool,
) ([]memory_record.MemorySummary, error) {
	var parts []string
	var arguments []any
	parts = append(
		parts,
		`SELECT DISTINCT m.identifier, m.name, m.description, m.type, m.scope, m.ordinal, m.update_time, m.parent_identifier
		FROM memory m`,
	)

	if tag != "" {
		parts = append(
			parts,
			`JOIN memory_tag t ON t.memory_identifier = m.identifier AND t.tag = ?`,
		)
		arguments = append(arguments, tag)
	}

	parts = append(parts, `WHERE 1=1`)

	if activeOnly {
		parts = append(parts, `AND m.is_active = 1`)
	}

	if memoryType != "" {
		parts = append(parts, `AND m.type = ?`)
		arguments = append(arguments, memoryType)
	}

	if scope != constant.AllScope {
		parts = append(parts, `AND m.scope = ?`)
		arguments = append(arguments, scope)
	}

	if rootsOnly != nil && *rootsOnly {
		parts = append(parts, `AND m.parent_identifier IS NULL`)
	}

	parts = append(parts, `ORDER BY m.update_time DESC`)
	rows, e := s.database.QueryContext(x, join.Space(parts...), arguments...)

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
			&m.Ordinal,
			&m.UpdateTime,
			&m.ParentIdentifier,
		)

		if e != nil {
			return nil, e
		}

		m.Tags = s.memoryTags(x, m.Identifier)
		result = append(result, m)
	}

	return result, nil
}
