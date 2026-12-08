package service

import "github.com/funtimecoding/soil/pkg/event/stream_event"

func (s *Service) Unsubscribe(c chan *stream_event.Event) {
	s.notifier.Unsubscribe(c)
}
