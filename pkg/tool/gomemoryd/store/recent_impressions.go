package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) RecentImpressions(x context.Context, since string) ([]memory_record.Impression, error) {
	rows, e := s.database.QueryContext(
		x,
		`SELECT identifier, content, source, create_time
		FROM impression WHERE create_time > ? ORDER BY identifier DESC`,
		since,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []memory_record.Impression

	for rows.Next() {
		var i memory_record.Impression
		e := rows.Scan(&i.Identifier, &i.Content, &i.Source, &i.CreateTime)

		if e != nil {
			return nil, e
		}

		result = append(result, i)
	}

	return result, nil
}
