package event_stream

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/stream_event"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"io"
	"sync"
)

type Stream struct {
	mutex     sync.Mutex
	requester *requester.Requester
	locator   string
	events    chan<- *stream_event.Event
	last      string
	body      io.ReadCloser
}
