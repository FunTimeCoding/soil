package store

import (
	"context"
	"database/sql"
	"errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/save_option"
	"time"
)

func (s *Store) UpdateMemory(
	x context.Context,
	identifier int64,
	o *save_option.Option,
	at time.Time,
) ([]int64, error) {
	now := at.UTC().Format(time.RFC3339)
	t, e := s.database.BeginTx(x, nil)

	if e != nil {
		return nil, e
	}

	defer rollback(t)
	var name, scope string
	e = t.QueryRowContext(
		x,
		`SELECT name, scope FROM memory WHERE identifier = ?`,
		identifier,
	).Scan(&name, &scope)

	if errors.Is(e, sql.ErrNoRows) {
		return nil, not_found.New(constant.MemoryKind, identifier)
	}

	if e != nil {
		return nil, e
	}

	renamed := o.Name != name

	if renamed {
		if e = renameCheck(x, t, identifier, scope, o.Name); e != nil {
			return nil, e
		}
	}

	if e = writeMemory(x, t, identifier, o, now); e != nil {
		return nil, e
	}

	var rewritten []int64

	if renamed {
		rewritten, e = rewriteCitations(
			x,
			t,
			citation(scope, name),
			citation(scope, o.Name),
			o.Source,
			now,
		)

		if e != nil {
			return nil, e
		}
	}

	return rewritten, t.Commit()
}
