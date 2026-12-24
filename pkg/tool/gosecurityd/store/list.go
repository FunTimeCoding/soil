package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/flag"
)

func (s *Store) List(x context.Context, includeMitigated bool) ([]flag.Flag, error) {
	q := s.database.WithContext(x).Model(flag.Stub())

	if !includeMitigated {
		q = q.Where(map[string]any{"mitigated": false})
	}

	var result []flag.Flag

	if e := q.Order(constant.NewestFlagOrder).Find(&result).Error; e != nil {
		return nil, fmt.Errorf("list flags: %w", e)
	}

	return result, nil
}
