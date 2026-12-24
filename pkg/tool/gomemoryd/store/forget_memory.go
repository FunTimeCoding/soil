package store

import (
	"context"
	"database/sql"
	"errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"time"
)

func (s *Store) ForgetMemory(
	x context.Context,
	identifier int64,
	source string,
	at time.Time,
) error {
	now := at.UTC().Format(time.RFC3339)
	t, e := s.database.BeginTx(x, nil)

	if e != nil {
		return e
	}

	defer rollback(t)
	_, e = t.ExecContext(
		x,
		`UPDATE memory SET is_active = 0, update_time = ? WHERE identifier = ?`,
		now,
		identifier,
	)

	if e != nil {
		return e
	}

	var name, content, description string
	e = t.QueryRowContext(
		x,
		`SELECT name, content, description FROM memory WHERE identifier = ?`,
		identifier,
	).Scan(&name, &content, &description)

	if errors.Is(e, sql.ErrNoRows) {
		return not_found.New(constant.MemoryKind, identifier)
	}

	if e != nil {
		return e
	}

	_, e = t.ExecContext(
		x,
		`INSERT INTO memory_version (memory_identifier, name, content, description, change_time, change_type, source)
		VALUES (?, ?, ?, ?, ?, 'forgotten', ?)`,
		identifier,
		name,
		content,
		description,
		now,
		source,
	)

	if e != nil {
		return e
	}

	return t.Commit()
}
