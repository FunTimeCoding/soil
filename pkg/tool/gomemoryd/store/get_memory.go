package store

import (
	"context"
	"database/sql"
	"errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) GetMemory(x context.Context, identifier int64) (*memory_record.Memory, error) {
	row := s.database.QueryRowContext(
		x,
		`SELECT identifier, name, content, description, type, scope, create_time, update_time, is_active, parent_identifier,
			provenance_file, provenance_anchor, provenance_hash, ordinal
		FROM memory WHERE identifier = ?`,
		identifier,
	)
	m := memory_record.NewMemory()
	var active int
	e := row.Scan(
		&m.Identifier,
		&m.Name,
		&m.Content,
		&m.Description,
		&m.Type,
		&m.Scope,
		&m.CreateTime,
		&m.UpdateTime,
		&active,
		&m.ParentIdentifier,
		&m.ProvenanceFile,
		&m.ProvenanceAnchor,
		&m.ProvenanceHash,
		&m.Ordinal,
	)

	if errors.Is(e, sql.ErrNoRows) {
		return nil, not_found.New(constant.MemoryKind, identifier)
	}

	if e != nil {
		return nil, e
	}

	m.IsActive = active == 1
	m.Tags = s.memoryTags(x, identifier)
	m.Metadata = s.memoryMetadata(x, identifier)

	return m, nil
}
