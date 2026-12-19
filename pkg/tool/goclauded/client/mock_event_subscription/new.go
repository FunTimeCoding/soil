package mock_event_subscription

import "github.com/funtimecoding/soil/pkg/tool/goclauded/types/stream_event"

func New(events chan *stream_event.Event) *Subscription {
	return &Subscription{events: events}
}
