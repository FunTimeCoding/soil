package store

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func rewriteCitation(
	x context.Context,
	t *sql.Tx,
	v *memory_record.Version,
	source string,
	now string,
) error {
	_, e := t.ExecContext(
		x,
		`UPDATE memory SET content = ?, update_time = ? WHERE identifier = ?`,
		v.Content,
		now,
		v.MemoryIdentifier,
	)

	if e != nil {
		return e
	}

	_, e = t.ExecContext(
		x,
		`INSERT INTO memory_version (memory_identifier, name, content, description, change_time, change_type, source)
		VALUES (?, ?, ?, ?, ?, 'rewritten', ?)`,
		v.MemoryIdentifier,
		v.Name,
		v.Content,
		v.Description,
		now,
		source,
	)

	return e
}
