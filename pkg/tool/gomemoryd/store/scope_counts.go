package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) ScopeCounts(x context.Context) ([]memory_record.ScopeCount, error) {
	rows, e := s.database.QueryContext(
		x,
		`SELECT scope, COUNT(*) FROM memory WHERE is_active = 1
		GROUP BY scope ORDER BY COUNT(*) DESC, scope`,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []memory_record.ScopeCount

	for rows.Next() {
		var one memory_record.ScopeCount

		if f := rows.Scan(&one.Scope, &one.Count); f != nil {
			return nil, f
		}

		result = append(result, one)
	}

	return result, rows.Err()
}
