package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/store/record"
)

func (s *Service) reindexRewritten(x context.Context, identifiers []int64) ([]*record.Memory, error) {
	var result []*record.Memory

	for _, identifier := range identifiers {
		m, e := s.store.GetMemory(identifier)

		if e != nil {
			return nil, e
		}

		s.index(x, m)
		result = append(result, m)
	}

	return result, nil
}
