package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) reindexRewritten(x context.Context, identifiers []int64) ([]*memory_record.Memory, error) {
	var result []*memory_record.Memory

	for _, identifier := range identifiers {
		m, e := s.store.GetMemory(x, identifier)

		if e != nil {
			return nil, e
		}

		s.index(x, m)
		result = append(result, m)
	}

	return result, nil
}
