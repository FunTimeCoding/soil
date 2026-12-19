package event_subscription

import (
	"github.com/funtimecoding/soil/pkg/peer/connection_supervisor"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/stream_event"
)

func New(h *connection_supervisor.Supervisor, events chan *stream_event.Event) *Subscription {
	return &Subscription{supervisor: h, events: events}
}
