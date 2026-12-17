package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/store/record"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/store/save_option"
)

func (s *Service) UpdateMemory(
	x context.Context,
	identifier int64,
	o *save_option.Option,
) (*record.Memory, []*record.Memory, error) {
	if e := checkDescription(o.Description); e != nil {
		return nil, nil, e
	}

	existing, e := s.store.GetMemory(identifier)

	if e != nil {
		return nil, nil, e
	}

	keepStored(o, existing)
	rewritten, e := s.store.UpdateMemory(identifier, o, s.clock())

	if e != nil {
		return nil, nil, e
	}

	m, e := s.store.GetMemory(identifier)

	if e != nil {
		return nil, nil, e
	}

	s.index(x, m)
	citing, e := s.reindexRewritten(x, rewritten)

	if e != nil {
		return nil, nil, e
	}

	return m, citing, nil
}
