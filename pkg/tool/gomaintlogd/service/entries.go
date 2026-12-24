package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
)

func (s *Service) Entries(x context.Context, f *entry_filter.Filter) ([]entry.Entry, error) {
	if l := f.Criteria().Limit; l != nil && *l <= 0 {
		return nil, validation.New(constant.LimitNotPositive)
	}

	result, e := s.store.List(x, f)

	if e != nil {
		return nil, e
	}

	named := make([]*entry.Entry, 0, len(result))

	for i := range result {
		named = append(named, &result[i])
	}

	if g := s.name(x, named...); g != nil {
		return nil, g
	}

	return result, nil
}
