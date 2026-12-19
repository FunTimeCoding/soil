package mock_event_subscription

import "github.com/funtimecoding/soil/pkg/tool/goclauded/types/stream_event"

func (s *Subscription) Events() <-chan *stream_event.Event {
	return s.events
}
