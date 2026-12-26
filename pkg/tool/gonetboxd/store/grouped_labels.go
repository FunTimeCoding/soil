package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/store/label"
)

func (s *Store) GroupedLabels(
	x context.Context,
	objectType string,
	identifiers []int64,
) (map[int64][]*label.Label, error) {
	result := map[int64][]*label.Label{}

	if len(identifiers) == 0 {
		return result, nil
	}

	var v []*label.Label
	e := s.database.WithContext(x).
		Where(
			"object_type = ? AND object_identifier IN ?",
			objectType,
			identifiers,
		).
		Order(constant.KeyColumn).
		Find(&v).Error

	if e != nil {
		return nil, e
	}

	for _, l := range v {
		result[l.ObjectIdentifier] = append(result[l.ObjectIdentifier], l)
	}

	return result, nil
}
