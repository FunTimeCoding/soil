package store

import (
	"context"
	"fmt"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) ListIncidentRelations(
	x context.Context,
	identifiers []int64,
) ([]memory_record.RelationOverview, error) {
	if len(identifiers) == 0 {
		return nil, nil
	}

	placeholders := make([]string, 0, len(identifiers))
	var arguments []any

	for _, identifier := range identifiers {
		placeholders = append(placeholders, stringsConstant.Question)
		arguments = append(arguments, identifier)
	}

	set := join.CommaSpace(placeholders)

	return s.relationOverviews(
		x,
		[]string{
			fmt.Sprintf(
				"(r.source_identifier IN (%s) OR r.target_identifier IN (%s))",
				set,
				set,
			),
		},
		"s.name, t.name",
		append(arguments, arguments...)...,
	)
}
