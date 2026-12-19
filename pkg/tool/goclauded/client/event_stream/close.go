package event_stream

import "github.com/funtimecoding/soil/pkg/errors"

func (s *Stream) Close() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.requester.Close()

	if s.body == nil {
		return
	}

	errors.LogClose(s.body)
	s.body = nil
}
