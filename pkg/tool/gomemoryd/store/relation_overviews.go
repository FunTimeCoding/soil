package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"strings"
)

func (s *Store) relationOverviews(
	x context.Context,
	conditions []string,
	order string,
	arguments ...any,
) ([]memory_record.RelationOverview, error) {
	where := append(
		[]string{"s.is_active = 1", "t.is_active = 1"},
		conditions...,
	)
	rows, e := s.database.QueryContext(
		x,
		fmt.Sprintf(
			`SELECT r.source_identifier, s.name, s.scope,
				r.target_identifier, t.name, t.scope,
				r.type, r.create_time
			FROM memory_relation r
			JOIN memory s ON s.identifier = r.source_identifier
			JOIN memory t ON t.identifier = r.target_identifier
			WHERE %s
			ORDER BY %s`,
			strings.Join(where, " AND "),
			order,
		),
		arguments...,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []memory_record.RelationOverview

	for rows.Next() {
		var r memory_record.RelationOverview
		f := rows.Scan(
			&r.SourceIdentifier,
			&r.SourceName,
			&r.SourceScope,
			&r.TargetIdentifier,
			&r.TargetName,
			&r.TargetScope,
			&r.Type,
			&r.CreateTime,
		)

		if f != nil {
			return nil, f
		}

		result = append(result, r)
	}

	return result, nil
}
