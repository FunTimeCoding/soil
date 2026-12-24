package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/label"
)

func (s *Store) SessionLabels(
	x context.Context,
	sessionIdentifiers []string,
) (map[string][]label.Label, error) {
	result := map[string][]label.Label{}

	if len(sessionIdentifiers) == 0 {
		return result, nil
	}

	var rows []label.Label
	e := s.database.WithContext(x).Where(
		"session_identifier IN ?",
		sessionIdentifiers,
	).Order(
		constant.Key,
	).Order(
		constant.Value,
	).Find(
		&rows,
	).Error

	if e != nil {
		return nil, e
	}

	for _, row := range rows {
		result[row.SessionIdentifier] = append(
			result[row.SessionIdentifier],
			row,
		)
	}

	return result, nil
}
