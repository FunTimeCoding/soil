package service

import "github.com/funtimecoding/soil/pkg/event/stream_event"

func (s *Service) Subscribe() chan *stream_event.Event {
	return s.notifier.Subscribe()
}
