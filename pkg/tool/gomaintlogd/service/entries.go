package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/filter"
)

func (s *Service) Entries(f *filter.Filter) ([]entry.Entry, error) {
	result, e := s.store.List(f)

	if e != nil {
		return nil, e
	}

	named := make([]*entry.Entry, 0, len(result))

	for i := range result {
		named = append(named, &result[i])
	}

	if g := s.name(named...); g != nil {
		return nil, g
	}

	return result, nil
}
