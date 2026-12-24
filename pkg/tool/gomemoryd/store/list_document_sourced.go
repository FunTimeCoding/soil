package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) ListDocumentSourced(x context.Context, scope string) ([]memory_record.SourcedMemory, error) {
	rows, e := s.database.QueryContext(
		x,
		`SELECT identifier, name, parent_identifier, provenance_file, provenance_anchor, provenance_hash, ordinal
		FROM memory
		WHERE scope = ? AND provenance_file != '' AND is_active = 1
		ORDER BY provenance_file, ordinal`,
		scope,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []memory_record.SourcedMemory

	for rows.Next() {
		var m memory_record.SourcedMemory
		e := rows.Scan(
			&m.Identifier,
			&m.Name,
			&m.ParentIdentifier,
			&m.ProvenanceFile,
			&m.ProvenanceAnchor,
			&m.ProvenanceHash,
			&m.Ordinal,
		)

		if e != nil {
			return nil, e
		}

		result = append(result, m)
	}

	return result, nil
}
