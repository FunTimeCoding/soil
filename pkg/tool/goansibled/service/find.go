package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/playbook_text"
)

func (s *Service) Find(x context.Context, identifier uint) (*run.Run, error) {
	result, e := s.store.Find(x, identifier)

	if e != nil {
		return nil, e
	}

	events, f := s.events.Events(x, identifier)

	if f != nil {
		return nil, f
	}

	if len(events) == 0 {
		return result, nil
	}

	result.Output = playbook_text.Render(events)

	return result, nil
}
