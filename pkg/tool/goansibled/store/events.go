package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
)

func (s *Store) Events(x context.Context, run uint) ([]*ansible_event.Event, error) {
	lines, e := s.Lines(x, run)

	if e != nil {
		return nil, e
	}

	var result []*ansible_event.Event

	for _, l := range lines {
		if v, f := ansible_event.Parse([]byte(l.Content)); f == nil {
			result = append(result, v)
		}
	}

	return result, nil
}
