package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) GetMemoryGroup(
	x context.Context,
	identifier int64,
) (*memory_record.Memory, []memory_record.Memory, error) {
	parent, e := s.store.GetMemory(x, identifier)

	if e != nil {
		return nil, nil, e
	}

	summaries, e := s.store.ListChildren(x, identifier)

	if e != nil {
		return nil, nil, e
	}

	var children []memory_record.Memory

	for _, sum := range summaries {
		m, f := s.store.GetMemory(x, sum.Identifier)

		if f != nil {
			continue
		}

		children = append(children, *m)
	}

	return parent, children, nil
}
