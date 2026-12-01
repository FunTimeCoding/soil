package event_store

import "github.com/funtimecoding/soil/pkg/tool/goansibled/types/run_event"

func (s *Store) Events(run uint) ([]*run_event.Event, error) {
	lines, e := s.Lines(run)

	if e != nil {
		return nil, e
	}

	var result []*run_event.Event

	for _, l := range lines {
		if v, f := run_event.Parse([]byte(l.Content)); f == nil {
			result = append(result, v)
		}
	}

	return result, nil
}
