package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
)

func (s *Service) Entry(x context.Context, identifier uint) (*entry.Entry, error) {
	result, e := s.store.Get(x, identifier)

	if e != nil {
		return nil, e
	}

	if f := s.name(x, result); f != nil {
		return nil, f
	}

	return result, nil
}
