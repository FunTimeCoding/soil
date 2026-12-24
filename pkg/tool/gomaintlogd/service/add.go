package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
)

func (s *Service) Add(x context.Context, e *entry.Entry) error {
	if f := check(e); f != nil {
		return f
	}

	if f := s.store.Add(x, e); f != nil {
		return f
	}

	s.notifier.NotifyDebounced()

	return s.name(x, e)
}
