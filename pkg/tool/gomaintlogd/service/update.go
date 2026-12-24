package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/change"
)

func (s *Service) Update(
	x context.Context,
	identifier uint,
	c *change.Change,
) (*entry.Entry, error) {
	result, e := s.store.Get(x, identifier)

	if e != nil {
		return nil, e
	}

	c.Apply(result)

	if f := check(result); f != nil {
		return nil, f
	}

	if f := s.store.Update(x, result); f != nil {
		return nil, f
	}

	s.notifier.NotifyDebounced()

	if f := s.name(x, result); f != nil {
		return nil, f
	}

	return result, nil
}
