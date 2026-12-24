package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) ListFullMemories(
	x context.Context,
	tag string,
	scope string,
) ([]memory_record.Memory, error) {
	summaries, e := s.store.ListMemories(x, "", tag, scope, true)

	if e != nil {
		return nil, e
	}

	var result []memory_record.Memory

	for _, sum := range summaries {
		m, e := s.store.GetMemory(x, sum.Identifier)

		if e != nil {
			continue
		}

		result = append(result, *m)
	}

	return result, nil
}
