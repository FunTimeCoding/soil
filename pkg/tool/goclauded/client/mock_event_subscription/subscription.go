package mock_event_subscription

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/stream_event"
	"sync"
)

type Subscription struct {
	events    chan *stream_event.Event
	closeOnce sync.Once
}
