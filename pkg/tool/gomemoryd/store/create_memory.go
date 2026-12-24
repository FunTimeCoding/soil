package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/save_option"
	"time"
)

func (s *Store) CreateMemory(
	x context.Context,
	o *save_option.Option,
	at time.Time,
) (int64, error) {
	now := at.UTC().Format(time.RFC3339)
	t, e := s.database.BeginTx(x, nil)

	if e != nil {
		return 0, e
	}

	defer rollback(t)
	result, e := t.ExecContext(
		x,
		`INSERT INTO memory (name, content, description, type, scope, create_time, update_time, parent_identifier,
			provenance_file, provenance_anchor, provenance_hash, ordinal)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		o.Name,
		o.Content,
		o.Description,
		o.Type,
		o.Scope,
		now,
		now,
		o.ParentIdentifier,
		o.ProvenanceFile,
		o.ProvenanceAnchor,
		o.ProvenanceHash,
		o.Ordinal,
	)

	if e != nil {
		return 0, e
	}

	identifier, e := result.LastInsertId()

	if e != nil {
		return 0, e
	}

	_, e = t.ExecContext(
		x,
		`INSERT INTO memory_version (memory_identifier, name, content, description, change_time, change_type, source)
		VALUES (?, ?, ?, ?, ?, 'created', ?)`,
		identifier,
		o.Name,
		o.Content,
		o.Description,
		now,
		o.Source,
	)

	if e != nil {
		return 0, e
	}

	for _, tag := range o.Tags {
		_, e = t.ExecContext(
			x,
			`INSERT INTO memory_tag (memory_identifier, tag) VALUES (?, ?)`,
			identifier,
			tag,
		)

		if e != nil {
			return 0, e
		}
	}

	for key, value := range o.Metadata {
		_, e = t.ExecContext(
			x,
			`INSERT INTO memory_metadata (memory_identifier, key, value) VALUES (?, ?, ?)`,
			identifier,
			key,
			value,
		)

		if e != nil {
			return 0, e
		}
	}

	return identifier, t.Commit()
}
