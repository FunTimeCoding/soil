package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/save_option"
)

func (s *Service) UpdateMemory(
	x context.Context,
	identifier int64,
	o *save_option.Option,
) (*memory_record.Memory, []*memory_record.Memory, error) {
	if e := checkDescription(o.Description); e != nil {
		return nil, nil, e
	}

	existing, e := s.store.GetMemory(x, identifier)

	if e != nil {
		return nil, nil, e
	}

	keepStored(o, existing)
	rewritten, e := s.store.UpdateMemory(x, identifier, o, s.clock())

	if e != nil {
		return nil, nil, e
	}

	y := context.WithoutCancel(x)
	m, e := s.store.GetMemory(y, identifier)

	if e != nil {
		return nil, nil, e
	}

	s.index(y, m)
	citing, e := s.reindexRewritten(y, rewritten)

	if e != nil {
		return nil, nil, e
	}

	return m, citing, nil
}
