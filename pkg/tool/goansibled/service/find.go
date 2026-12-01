package service

import (
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/run_view"
)

func (s *Service) Find(identifier uint) (*run.Run, error) {
	result, e := s.store.Find(identifier)

	if e != nil {
		return nil, e
	}

	events, f := s.events.Events(identifier)

	if f != nil {
		return nil, f
	}

	if len(events) == 0 {
		return result, nil
	}

	result.Output = run_view.Render(events)

	return result, nil
}
