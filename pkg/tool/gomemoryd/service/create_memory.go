package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/save_option"
)

func (s *Service) CreateMemory(x context.Context, o *save_option.Option) (*memory_record.Memory, error) {
	if o.Scope == constant.AllScope || o.Scope == constant.DefaultScope {
		return nil, validation.New("scope name is reserved: %s", o.Scope)
	}

	if e := checkDescription(o.Description); e != nil {
		return nil, e
	}

	if o.Type == "" {
		o.Type = "feedback"
	}

	o.Metadata = applyBase(o.Metadata, o.Base)
	identifier, e := s.store.CreateMemory(o, s.clock())

	if e != nil {
		return nil, e
	}

	m, e := s.store.GetMemory(identifier)

	if e != nil {
		return nil, e
	}

	s.index(x, m)

	return m, nil
}
