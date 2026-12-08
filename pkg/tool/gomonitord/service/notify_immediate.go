package service

import "github.com/funtimecoding/soil/pkg/event/stream_event"

func (s *Service) NotifyImmediate(e *stream_event.Event) {
	s.notifier.NotifyImmediate(e)
}
