package mock_notifier

import (
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"sync"
)

type Notifier struct {
	mutex       sync.Mutex
	subscribers map[chan *stream_event.Event]struct{}
	Notified    int
	Immediate   []*stream_event.Event
}
